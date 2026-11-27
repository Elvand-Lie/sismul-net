# SismulNet

A web control plane for multi-region WireGuard VPNs (Tugas Besar Sistem Multimedia,
Kelompok 14). Users sign in, register devices, pick a region, receive a one-time
configuration and QR code, and revoke access later. Administrators see node health,
reconcile errors, unmanaged drift, users and an audit log.

```
Browser ──HTTP──> Go control plane (Gin, html/template, HTMX, Bootstrap 5)
                     │ desired state
                  PostgreSQL ──> one reconciler goroutine per node ──restricted SSH──> WireGuard node
Client device ──WireGuard UDP 51820──────────────────────────────────────────────────> same node
```

Handlers only write desired state (`pending`, `revoking`) to PostgreSQL. Only the
node's reconciler calls the `NodeDriver`, and it records `active`/`revoked` after the
node confirms the change. Failures keep the desired state and retry. Peers on a node
without a record are reported as drift and never deleted automatically.

**Deployment today:** one real node, the existing Ubuntu 24.04 WSL2 instance
(`local-1`, `10.8.1.0/24`). No Singapore/Frankfurt/Virginia VPS exists. Internet
egress through the node (Stage 2) is not approved, so issued configs are split-tunnel.
See [proposal status](docs/PROPOSAL_STATUS.md) for what is implemented, what was
verified on the real node and what still needs approval.

## Features

- Email/password sign-in (bcrypt), server-side PostgreSQL sessions (hashed tokens),
  user/admin roles, per-session CSRF tokens, cross-origin protection, login rate limiting.
- Devices with type icons, per-region address allocation, a one-time configuration with
  QR code, download/copy, live status via HTMX polling, revoke without reloading the page.
- Separate provisioning state (pending/active/revoking/revoked) and observed activity
  (never seen/active recently/inactive from the latest handshake).
- Admin: topology diagram, region health cards, failing provisioning, drift list,
  per-device transfer chart, user management (deactivation revokes devices), audit log.
- Multiple regions, each with its own `10.8.x.0/24`; a simulated `fake` driver for
  development without infrastructure (always labelled "simulated" in the UI).
- Templates and static assets are embedded: the control plane is one binary.

## Run

Requires Go 1.25.1+, PostgreSQL, the Windows OpenSSH client and, for the tunnel,
WireGuard for Windows. The configuration file is external because it holds the database
credential: `%LOCALAPPDATA%/SismulNet/control-plane/application.json`.

```powershell
cd C:\sismul-net
$config = "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
# First time only: give the first admin a login (password read without echo).
go run . -config $config -create-admin you@example.com -admin-name "Your name"
go run . -config $config        # http://127.0.0.1:8081
```

Without `-config`, `go run .` starts the original read-only monitor on :8080 (set
`SISMULNET_SSH_TARGET`/`SISMULNET_SSH_CONFIG`); it has no login and stays on loopback.
Admins create further accounts under **Users**. For the presentation use
`scripts/windows/Start-Demo.ps1` and follow [the demo runbook](docs/DEMO.md).

Optional `application.json` fields: per node `subnet` (default `10.8.1.0/24`) and
`driver` (`ssh` default, or `fake` for simulation); top level `activity_window_seconds`
(default 180), and for a future TLS reverse proxy `secure_cookies`, `allowed_hosts`,
`trusted_proxies` (see `deploy/`). The app only binds to `127.0.0.1`.

`GET /healthz` is an anonymous readiness probe (node state and server public key only).
`GET /api/nodes` returns full observations to admins.

## Test

```powershell
$env:SISMULNET_TEST_CONFIG = "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
go test ./... -count=1
go vet ./...
```

PostgreSQL tests create a throwaway schema in the `sismulnet_test` database and use the
in-memory `FakeDriver`; they never touch live data or the node. Without
`SISMULNET_TEST_CONFIG` they are skipped.

## Backup

`scripts/windows/Backup-Database.ps1` writes a `pg_dump` custom-format file to
`%LOCALAPPDATA%/SismulNet/backups` (user-only ACL, keeps 14). Restore with
`pg_restore --clean --if-exists --no-owner -d <database> <file>`.

## Files

- `main.go`, `application.go`: flags, configuration, startup, legacy :8080 monitor.
- `web.go`, `auth.go`, `devices.go`, `admin.go`: Gin routes, sessions, pages.
- `templates/`, `static/`: embedded HTML templates, Bootstrap 5, HTMX, app CSS/JS.
- `internal/store`: PostgreSQL schema migrations, desired state, accounts, audit log.
- `internal/reconcile`: per-node reconciler.
- `internal/node`: `NodeDriver`, restricted-SSH driver, simulated `FakeDriver`.
- `internal/wireguard`: key generation and client configuration.
- `scripts/ubuntu`: node provisioning, restricted status/management helpers.
- `scripts/windows`: demo launcher, SSH identities, tunnel checks, backup.
- `deploy/`: unapplied Caddy and systemd templates for a future VPS control plane.

Server keys stay on the node in `/etc/wireguard/`. Client private keys exist only in
the one-time response. Never commit private keys or the external configuration, and
review staged files: `.gitignore` is a safeguard, not a guarantee. Earlier stage
reports: [WSL review](docs/WSL_REVIEW.md), [Stage 1](docs/STAGE1_VERIFICATION.md),
[Stage 3](docs/STAGE3_VERIFICATION.md), [device milestone](docs/DEVICE_MILESTONE.md),
[isolated client](docs/CLIENT_TEST_VERIFICATION.md), [Stage 2 plan](docs/STAGE2_REVIEW.md).
