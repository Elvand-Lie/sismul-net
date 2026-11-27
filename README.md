# SismulNet

A web control plane for multi-region WireGuard VPNs (Tugas Besar Sistem Multimedia,
Kelompok 14, Telkom University). Users sign in, register devices, pick a region,
receive a one-time configuration and QR code, send their traffic through the region,
and revoke access later. Administrators see node health, reconcile errors, unmanaged
drift, users and an audit log.

```
Browser ─HTTP(S)─> Go control plane (Gin, html/template, HTMX, Bootstrap 5) ─> PostgreSQL
                      │ one reconciler goroutine per node (single writer)
                      └─ restricted SSH over the management tunnel ─> wg-peerctl (Go, wgctrl) ─> wg0
Client device ─WireGuard UDP 51820─> regional node ─NAT─> Internet
```

Handlers only write desired state (`pending`, `revoking`) to PostgreSQL. The node's
reconciler applies it through the `NodeDriver`, reads the result back, and only then
records `active` or `revoked`. Failures keep the desired state and retry. Peers on a
node without a record are reported as drift and removed only on an explicit admin
request; the node refuses to touch its gateway, the management peer and protected keys.

**Deployment today:** one real node, the Ubuntu 24.04 WSL2 instance on the laptop
(`local-1`, `10.8.1.0/24`, Internet egress enabled). It is not a VPS and not in
Singapore. The Singapore/Frankfurt/Virginia VPS deployment is fully prepared in
`deploy/` but needs rented servers and a domain. Status of every proposal item:
[docs/PROPOSAL_STATUS.md](docs/PROPOSAL_STATUS.md); evidence:
[docs/FINAL_VERIFICATION.md](docs/FINAL_VERIFICATION.md).

## Features

- Email/password sign-in (bcrypt), PostgreSQL sessions (hashed tokens), user/admin
  roles, CSRF tokens, cross-origin and Host checks, login rate limiting, audit log.
- Devices with type icons, per-region address allocation, full-tunnel (Internet via the
  region, DNS, IPv6 leak protection) or split-tunnel configs, one-time config + QR,
  live status via HTMX, revoke without reloading.
- Provisioning state (pending/active/revoking/revoked) separate from observed activity
  (never seen/active recently/inactive from the latest handshake).
- Admin: topology diagram, region cards, failing provisioning, drift list with explicit
  removal, per-device transfer chart, user management, audit log.
- Node: Go `wg-peerctl` with only `CAP_NET_ADMIN` (no sudo), idempotent provisioning,
  peer isolation, private-network blocking, NAT egress, boot-time peer restore.
- Multiple regions with their own `10.8.x.0/24`; a `fake` driver for simulations that
  the UI always labels as simulated. One binary with embedded templates and assets.

## Run the prototype (Windows)

Requirements: Go 1.25.1+, PostgreSQL 17 (`postgresql-x64-17` service), the OpenSSH
client, WireGuard for Windows and the WSL2 node.

```powershell
cd C:\sismul-net
.\scripts\windows\Start-Demo.ps1          # checks node + tunnel, starts http://127.0.0.1:8081
.\scripts\windows\Start-Demo.ps1 -CheckOnly
```

Sign in with the admin account from
`%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt`. See
[docs/DEMO.md](docs/DEMO.md) for the presentation walkthrough and recovery.

Control-plane commands (the config file is external because it holds credentials):

```powershell
$config = "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
go run . -config $config                                   # serve on 127.0.0.1:8081
go run . -config $config -create-admin you@example.com     # first admin (password from stdin)
go run . -config $config -reset-password you@example.com   # lost password (CLI only)
```

Per-node options in `application.json`: `subnet`, `driver` (`ssh`/`fake`), `egress`,
`dns`, `mtu`. Top level: `activity_window_seconds`, and for TLS deployment
`secure_cookies`, `allowed_hosts`, `trusted_proxies`.
`GET /healthz` is an anonymous probe; `GET /api/nodes` is admin-only JSON.

## Deploy

[docs/DEPLOYMENT.md](docs/DEPLOYMENT.md): regional node provisioning, the Linux
control plane behind Caddy, adding regions, backup/restore and rollback.

## Test

```powershell
$env:SISMULNET_TEST_CONFIG = "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
go test ./... -count=1; go vet ./...; go build ./...
python scripts\live-e2e.py            # live: real node, traffic, isolation, revoke, drift
python scripts\restart-rehearsal.py   # live: stops WSL (needs owner approval)
```

Database tests use throwaway schemas in `sismulnet_test`; without
`SISMULNET_TEST_CONFIG` they are skipped. Node checks: `scripts/node/verify-node.sh`.

## Layout

- `main.go`, `application.go`: flags, configuration, startup, admin bootstrap.
- `web.go`, `auth.go`, `devices.go`, `admin.go`: routes, sessions, pages.
- `templates/`, `static/`: embedded HTML, Bootstrap 5, HTMX, CSS/JS.
- `internal/store`: migrations, desired state, accounts, audit, drift requests.
- `internal/reconcile`: per-node reconciler. `internal/node`: NodeDriver, SSH and fake drivers.
- `internal/wireguard`: keys and client configs. `cmd/wg-peerctl`: node helper.
  `cmd/db-init`, `cmd/wg-client`: database bootstrap and manual client configs.
- `scripts/node`: provisioning, firewall, helper units, node verification, client test.
- `scripts/windows`: launcher, node access setup, backup/restore, endpoint tools.
- `deploy/`: region env files, control-plane config, Caddy, systemd, management tunnel.

Never commit private keys, client configs or the external configuration; review
staged files (`.gitignore` is a safeguard, not a guarantee).
