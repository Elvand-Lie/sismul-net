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

No database is required for this milestone. The existing device form remains a preview;
it does not claim to allocate or persist a real device. No simulated online nodes.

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
- `internal/node`: minimal read-only NodeDriver and real SSH implementation.

Client configs default to `%LOCALAPPDATA%/SismulNet/clients/sismul-local/`, outside this
workspace, with access restricted to the current user and LocalSystem. Server keys stay
on Ubuntu in `/etc/wireguard/`. The ignored `secrets/` directory remains a safeguard. Never send
private keys to chat, commit them, include them in reports, or run key commands with
shell tracing/transcription. This folder was not a Git checkout when inspected;
`.gitignore` protects future commits but does not replace reviewing staged files.
