# Deployment

Two deployments are described: the **running prototype** (Windows control plane +
Ubuntu WSL2 node, verified) and the **production layout** from the proposal (a Linux
control-plane VPS behind Caddy + regional VPS nodes in Singapore, Frankfurt and
Virginia). The production layout is fully prepared but **not deployed**: no VPS or
domain exists yet. Never label the WSL node as Singapore.

## Architecture recap

```
Browser ─HTTPS─> Caddy ─> sismulnet (127.0.0.1:8081) ─> PostgreSQL
                                │ one reconciler per node
                                └─ WireGuard management tunnel (control plane = .2 of every region)
                                     └─ SSH 10.8.x.1:2222 (status) / :2223 (manage, forced commands)
                                          └─ wg-peerctl (Go, wgctrl, CAP_NET_ADMIN) ─> wg0
Client device ─WireGuard UDP 51820─> regional node ─NAT─> Internet
```

The management SSH listeners bind only to the node's tunnel gateway and accept only
the control plane's management address (.2), so SSH is never exposed to the Internet.
Each node allows the control plane to reach only its gateway, and blocks clients
from each other, from node services and from private networks.

## 1. Regional node (any Ubuntu 22.04/24.04 VPS, also the WSL prototype)

On the control plane, build the helper and copy `scripts/node/` to the node:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o scripts/node/sismulnet-peerctl ./cmd/wg-peerctl
scp -r scripts/node deploy/nodes/singapore.env.example admin@SINGAPORE_IP:sismulnet/
```

On the node (as root), with the control plane's SSH public keys and the management
WireGuard public key filled into the env file (`NODE_SUBNET`, `MANAGEMENT_PEER_KEY`,
`EGRESS=yes`):

```bash
cd sismulnet && cp singapore.env.example singapore.env && nano singapore.env
STATUS_KEY_FILE=status.pub MANAGE_KEY_FILE=manage.pub bash node/provision-node.sh --apply singapore.env
bash node/verify-node.sh
```

The script installs WireGuard, creates the node key (it never leaves the node),
configures `wg0` and the protected management peer, the firewall (peer isolation,
private ranges blocked, NAT, IPv6 drop, MSS clamp, `ip_forward=1` persisted),
the restricted accounts, the capability helper and the two SSH listeners. It prints
the **node public key** and the **SSH host key fingerprint**: copy both to the control
plane through a trusted channel (the provider console). Rerunning it changes nothing.
It refuses to overwrite an unmanaged `wg0.conf`, a different management peer, or a
rotated SSH key, and stops if UFW/firewalld is active. Open UDP 51820 in the cloud
provider's firewall; no other inbound port is needed by SismulNet.

Region subnets: Singapore `10.8.1.0/24`, Frankfurt `10.8.2.0/24`, Virginia
`10.8.3.0/24` (templates in `deploy/nodes/`). The WSL prototype also uses
`10.8.1.0/24`, so retire it before deploying Singapore with the same database.

## 2. Control-plane VPS (Linux)

```bash
# Packages
apt-get install -y postgresql wireguard-tools caddy openssh-client
# Database (peer auth for the postgres user; the app role gets a random password)
sudo -u postgres createuser --pwprompt sismulnet_app
sudo -u postgres createdb --owner sismulnet_app sismulnet
# Service user and secrets (mode 600/700, owned by sismulnet)
useradd --system --home /var/lib/sismulnet --create-home sismulnet
install -d -o sismulnet -g sismulnet -m 700 /etc/sismulnet /etc/sismulnet/ssh
ssh-keygen -t ed25519 -N '' -f /etc/sismulnet/ssh/status_ed25519
ssh-keygen -t ed25519 -N '' -f /etc/sismulnet/ssh/manage_ed25519
chown -R sismulnet:sismulnet /etc/sismulnet
# Management tunnel to every region
(umask 077; wg genkey > /etc/wireguard/sn-mgmt.key); wg pubkey < /etc/wireguard/sn-mgmt.key
cp deploy/control-plane/sn-mgmt.conf.example /etc/wireguard/sn-mgmt.conf   # fill in node keys/IPs
systemctl enable --now wg-quick@sn-mgmt
```

Then:

1. `deploy/control-plane/ssh_config.example` → `/etc/sismulnet/ssh/config`; put each
   node's host key in `/etc/sismulnet/ssh/known_hosts` as `[10.8.x.1]:2222 ssh-ed25519 …`
   and the same for `:2223`, after comparing it with the fingerprint printed on the node.
2. `deploy/control-plane/application.json.example` → `/etc/sismulnet/application.json`
   (mode 600): database password, each node's endpoint and public key, the domain in
   `allowed_hosts`, `secure_cookies: true`, `trusted_proxies: ["127.0.0.1"]`.
3. Build and install: `go build -o /usr/local/bin/sismulnet .` (templates and assets
   are embedded). Create the first admin:
   `sudo -u sismulnet sismulnet -config /etc/sismulnet/application.json -create-admin you@example.com`
   (password read without echo). Lost admin password: `-reset-password EMAIL`.
4. `deploy/control-plane/sismulnet.service` → `/etc/systemd/system/`, then
   `systemctl enable --now sismulnet`. Migrations run automatically at startup.
5. `deploy/control-plane/Caddyfile` → `/etc/caddy/Caddyfile` with the real domain;
   `systemctl reload caddy`. Caddy obtains and renews the TLS certificate.
6. Backups: `install -d -o postgres -m 700 /var/backups/sismulnet`, copy the backup
   service and timer from `deploy/control-plane/`, `systemctl enable --now sismulnet-backup.timer`.

Adding a region later needs no code change: provision the node, add a peer to
`sn-mgmt.conf`, add an SSH alias + known_hosts entry, add the node to
`application.json` with its own `10.8.x.0/24`, and restart `sismulnet`.
Mark a node `"driver": "fake"` only for simulations; the UI labels it simulated.

## 3. Running prototype (Windows + WSL2)

Already installed and verified. Reproducible setup and re-verification:

```powershell
.\scripts\windows\Configure-NodeAccess.ps1 -Apply   # keys, provisioning, pinned host keys (idempotent)
.\scripts\windows\Start-Demo.ps1                     # start/check everything; -RestartApps, -CheckOnly
```

The external config is `%LOCALAPPDATA%\SismulNet\control-plane\application.json`; the
admin login for the prototype is in `admin-credentials.txt` next to it (user-only ACL).
PostgreSQL 17 runs as the Windows service `postgresql-x64-17` (manual start, needs an
elevated shell). `deploy/nodes/local-wsl.env` describes the WSL node.

## 4. Backup and restore

| | Windows prototype | Linux control plane |
|---|---|---|
| Backup | `scripts\windows\Backup-Database.ps1` (custom format, keeps 14, user-only ACL) | `sismulnet-backup.timer` (daily 02:00, keeps 14 days) |
| Verify / restore | `scripts\windows\Restore-Database.ps1 -Dump <file> -TargetDatabase <new>` | `createdb sismulnet_restored && pg_restore --no-owner -d sismulnet_restored <file>` |

Restores always go into a **new** database, never over the live one. To recover:
stop the control plane, restore into a new database, check the row counts the script
prints, point `database_url` at it (or rename databases), start the control plane.
The reconciler then re-applies every active peer from the restored desired state;
peers on nodes that the restored database does not know appear as drift and are not
deleted automatically.

## 5. Rollback of the node upgrade

```bash
/usr/local/libexec/sismulnet-firewall --remove      # removes only SISMULNET-* chains and jumps
rm -f /etc/sysctl.d/90-sismulnet.conf               # if this node should not forward
```

The earlier Python helpers and sudo rules can be reinstalled from Git commit `e8c8b58`
(`scripts/ubuntu/`). `wg0.conf`, the node key and the management peer are never
modified by the upgrade, so the tunnel itself needs no rollback.
