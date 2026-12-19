# Demonstration control plane in a GitHub Codespace

For the demo, the control plane runs in a GitHub Codespace instead of a rented VPS.
It is a temporary stand-in: start it for the demo, stop it afterwards. The nodes
keep running and keep their state; the codespace's PostgreSQL holds the devices
only while the codespace exists.

| Role | Where | Subnet |
|---|---|---|
| Control plane | GitHub Codespace (outbound only) | `.2` of every region |
| `tyo-1` Tokyo | Azure `japaneast`, Ubuntu 24.04 | 10.8.2.0/24 |
| `akl-1` Auckland | Azure `newzealandnorth`, Ubuntu 24.04 | 10.8.3.0/24 |
| `sel-1` Seoul | Azure `koreacentral`, Ubuntu 24.04 (B2ts_v2, paid from student credit) | 10.8.4.0/24 |

Why a codespace works: the management tunnel is dialled *from* the control plane
(`Endpoint = node:51820`, `PersistentKeepalive = 25`) and each node lists the
management peer without an endpoint, so the codespace needs no inbound port and its
changing egress IP does not matter. The dashboard is reached through GitHub's HTTPS
port forwarding (`https://<codespace>-8081.app.github.dev`), which terminates TLS;
the app listens on 127.0.0.1:8081 with secure cookies. Observed on 19 December 2026:
the forwarder rewrites `Host` and a same-origin `Origin` to `localhost:8081`, keeps a
foreign `Origin` and `Sec-Fetch-Site` (so cross-site form posts are still refused),
and passes `X-Forwarded-For` as the client sent it. The app therefore does not trust
that header: all visitors share the 127.0.0.1 login-rate buckets, which keeps password
guessing capped but lets a stranger lock logins for 15 minutes while the port is
public (rerun `start.sh` to clear it).

Limitation: a codespace cannot receive UDP, so a node behind NAT (the WSL laptop
node, 10.8.1.0/24) cannot join this control plane. It stays on the local Windows
control plane (DEPLOYMENT.md section 3).

## Secrets

`scripts/codespace/start.sh` reads only Codespaces user secrets scoped to this
repository; nothing secret is in Git. Set them with `gh secret set NAME --user
--app codespaces --repos Elvand-Lie/sismul-net`:

| Secret | Content |
|---|---|
| `SISMULNET_NODES` | JSON array: `id`, `region`, `endpoint`, `public_key`, `subnet` per node; optional numeric `latitude` and `longitude` place the node on the region map |
| `SISMULNET_MGMT_WG_KEY` | management WireGuard private key (its public key is each node's `MANAGEMENT_PEER_KEY`) |
| `SISMULNET_STATUS_SSH_KEY` / `SISMULNET_MANAGE_SSH_KEY` | base64 Ed25519 private keys for `sismul-status` / `sismul-manage` |
| `SISMULNET_KNOWN_HOSTS` | base64 known_hosts: `[10.8.x.1]:2222` and `:2223` with each node's host key, pinned from the fingerprint `provision-node.sh` printed |
| `SISMULNET_ADMIN_EMAIL` / `SISMULNET_ADMIN_PASSWORD` | first admin account (created once) |

The owner keeps the private originals outside the repository.

## Nodes

Provision each node as in DEPLOYMENT.md section 1, with an env file such as:

```bash
NODE_SUBNET=10.8.2.0/24            # Auckland: 10.8.3.0/24, Seoul: 10.8.4.0/24
MANAGEMENT_PEER_KEY=<public key of SISMULNET_MGMT_WG_KEY>
EGRESS=yes
```

Tokyo is an ARM VM: build the helper with `GOARCH=arm64`.

## Demo day

```powershell
gh codespace create -R Elvand-Lie/sismul-net -m basicLinux32gb --idle-timeout 30m
gh codespace ssh -c <name> -- tail -n 20 ~/.sismulnet/sismulnet.log
gh codespace ports visibility 8081:public -c <name>   # only while phones must reach it
gh codespace stop -c <name>                            # after the demo
```

`start.sh` runs at every start: it rebuilds the tunnel, starts PostgreSQL, writes
`~/.sismulnet/application.json` (`reconcile_interval_seconds: 30`, as proposed) and
starts the app. Check the tunnel with `sudo wg show sn-mgmt` (a recent handshake per
node). Public port visibility exposes the login page, `/about` and `/healthz` (each
region's state, WireGuard public key and peer count) to anyone with the URL; leave it
private when nobody outside needs it.

## Public address on Vercel

https://sismul-net.vercel.app/ is a pure proxy to the codespace's port 8081
(`vercel.json`, no build). Two details make it work:

- The port must be **public** (`gh codespace ports visibility 8081:public -c NAME`):
  Vercel cannot sign in to GitHub.
- GitHub shows browsers a "development port" warning page before a public port, and
  its Continue button leaves Vercel. The Vercel route sets
  `X-Tunnel-Skip-AntiPhishing-Page: true` on every forwarded request, which skips it.

The dashboard is only up while the codespace runs, and the codespace's name is part of
the destination: after creating a new codespace, update `vercel.json` and run
`vercel deploy --prod`. The app sees the original browser `Origin` and
`Sec-Fetch-Site: same-origin`, so its cross-origin protection keeps working; a
cross-site request through Vercel was refused with 403 on 19 December 2026.
