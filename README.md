# SismulNet: self-hosted end-to-end milestone

Local Windows Go control plane -> restricted SSH observation -> self-hosted Ubuntu WireGuard node.
Windows WireGuard client -> UDP 51820 -> Ubuntu node (split tunnel verified).
IPv4 Internet forwarding through the node is Stage 2 and remains unapplied.

Deployment target: the existing Ubuntu 24.04.4 WSL2 instance (WSL 2.5.10, kernel
6.6.87.2). No dedicated VM or VPS exists. See [the WSL change review](docs/WSL_REVIEW.md)
for the approved scope and the pending stages. Stage 1 is now [verified](docs/STAGE1_VERIFICATION.md):
a real Windows-to-WSL handshake, gateway ping and transfer counters.
[Stage 3 is also verified](docs/STAGE3_VERIFICATION.md): the Go dashboard monitors the
real node through restricted SSH. Stage 2 Internet egress remains pending approval.
The [SSH review](docs/STAGE3_REVIEW.md) and [rollback](docs/STAGE3_ROLLBACK.md) record its scope.

The database-backed device dashboard is running at http://127.0.0.1:8081. Real web
creation, provisioning, persistence across restart and revocation are now
[verified](docs/DEVICE_MILESTONE.md) under the approved
[management scope](docs/DEVICE_MANAGEMENT_REVIEW.md). The original monitoring
application stays on port 8080; its legacy form remains a preview.

The new mode uses an external credential/config file:

```powershell
go run . -config "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
```

Stop only the existing device-app process before starting another on port 8081.
Use **Add device**, save the configuration from its one-time response, then open
the device detail page to observe provisioning. Revocation completes only after
the actual peer is absent. An active provisioned device can still have no handshake.
`cmd/db-init` bootstraps dedicated databases into an already-protected external output
directory; migrations run automatically and non-destructively at application startup.
The app binds to localhost, has form/origin protections, and does not claim multi-user auth.

For the presentation, use `scripts/windows/Start-Demo.ps1` (or `-CheckOnly`). See
[the demo and recovery runbook](docs/DEMO.md), [isolated-client test review](docs/CLIENT_TEST_REVIEW.md)
and [unapplied Stage 2 plan](docs/STAGE2_REVIEW.md). No WSL shutdown or endpoint/network
repair is performed by the launcher.
The [isolated Linux client test](docs/CLIENT_TEST_VERIFICATION.md) now verifies a fresh
handshake, gateway traffic, dashboard activity and lost access after web revocation.

For a fresh installation, first create an owner-only external configuration directory
and configure the reviewed status SSH identity. With PostgreSQL running and existing
admin access available, use `go run ./cmd/db-init -output <external-application.json>
-endpoint <actual-node-host:51820>`. It preserves existing databases/configuration and
stops on conflicting ownership. It reads optional `SISMULNET_ADMIN_DSN` from the
environment; do not put credentials in command arguments or weaken database authentication.
Then run the device app to apply its schema. The management installer requires the
separate live-change review documented above.

## Run locally

Requires Go 1.25.1+, Windows OpenSSH client and (for the tunnel) WireGuard for Windows.

```powershell
cd C:\sismul-net
go test ./...
go vet ./...
# For the already configured local monitoring identity:
$env:SISMULNET_SSH_TARGET = 'sismul-local-status'
$env:SISMULNET_SSH_CONFIG = Join-Path $env:LOCALAPPDATA 'SismulNet/ssh/config'
go run .
```

Open http://127.0.0.1:8080. Without node configuration it shows `unconfigured`.
If the demo instance is already running, use it or stop that SismulNet process before starting another.
`GET /api/node` returns the same observed status as JSON. The app binds only to loopback
and has no authentication; do not expose it through a public proxy.

See [the setup runbook](docs/SETUP.md) for the exact provisioning, configuration,
restricted SSH and verification sequence, and [the milestone report](docs/MILESTONE.md)
for what has actually been tested.

## Files

- `scripts/ubuntu/provision.sh`: explicit-apply Ubuntu installation, stable server key,
  forwarding, additive firewall/NAT rules, systemd persistence; never flushes rules.
- `scripts/ubuntu/wg-peerctl`: operator-only persistent peer addition, and public status.
- `scripts/ubuntu/install-status.sh`: dedicated forced-command SSH status account.
- `scripts/ubuntu/install-monitoring-ssh.sh`: isolated VPN-only SSH listener.
- `scripts/windows/Configure-Monitoring.ps1`: dedicated identity and host pinning.
- `scripts/windows/New-Client.ps1`: local CSPRNG WireGuard keys and ACL-protected config.
- `scripts/windows/Test-Ssh.ps1`: pinned-host SSH connectivity check.
- `scripts/windows/Verify-Tunnel.ps1`, `scripts/ubuntu/verify.sh`: fail on missing evidence.
- `internal/node`: NodeDriver with separate status and restricted management identities.
- `internal/store`, `internal/reconcile`: PostgreSQL lifecycle and peer reconciliation.
- `scripts/ubuntu/wg-manage`, `install-management.sh`: owned-peer helper and isolated listener.
- `scripts/windows/Configure-Management.ps1`: separate management key and pinned host trust.

Client configs default to `%LOCALAPPDATA%/SismulNet/clients/sismul-local/`, outside this
workspace, with access restricted to the current user and LocalSystem. Server keys stay
on Ubuntu in `/etc/wireguard/`. The ignored `secrets/` directory remains a safeguard. Never send
private keys to chat, commit them, include them in reports, or run key commands with
shell tracing/transcription. Git checkpoint `55843c7` preserves the original verified
baseline. `.gitignore` does not replace reviewing staged files for secrets.
