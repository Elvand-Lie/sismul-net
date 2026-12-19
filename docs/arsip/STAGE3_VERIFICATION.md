# Stage 3: real monitoring verification

Verified at **2026-11-16T20:05:57.043381+00:00**. The local Go application is running at
http://127.0.0.1:8080 and reads the actual WSL node through the reviewed restricted SSH
listener. NodeDriver remains the boundary between the dashboard and node access.

## Preflight and authentication

Before installation, ssh.service, ssh.socket and sshd.service were absent/inactive;
there were no reverse dependents, existing overrides, sshd processes, TCP 22/2222
listeners or conflicting sismul-status account. Original states are recorded in
`tmp/stage3/preflight.json`. The [mask rollback procedure](STAGE3_ROLLBACK.md) was
recorded before masks were created and has not been executed.

The reviewed UsePAM=yes/public-key-only configuration was checked against the standard
Ubuntu account policy. After installation, **actual public-key authentication succeeded
while passwd -S reports L (locked)**. Account/password expiration is never. No password
unlock, password authentication, keyboard-interactive authentication or existing PAM policy change
was needed. Only openssh-server, openssh-sftp-server and libwrap0 were installed; no
packages were upgraded. The package's masked-socket preset warning was expected:
the default service and socket remain masked/inactive, and only the dedicated listener runs.

## Real observations and restrictions

- Actual listener: **10.8.1.1:2222**, IPv4 only. No TCP 22 listener was started.
- Allowed user/source: sismul-status from 10.8.1.2, forced command `status`.
- Effective authentication: publickey only; root/password/interactive login disabled.
  Forwarding and PTY are disabled. Host key pinned through the local WSL console;
  a connection with an empty/untrusted host-key store was rejected.
- `status` returned actual public WireGuard JSON. `id`, `status extra` and `sudo -n id`
  were rejected with exit 2 and no command output.
- Direct permission checks rejected general sudo and extra arguments to the status
  wrapper. The account cannot read /etc/wireguard/wg0.conf. Its only sudo grant is
  the argument-free /usr/local/libexec/sismulnet-status wrapper.
- Go API and HTML dashboard show **operational**, **interface up**, **1 peer**,
  with latest handshake **2026-11-16T20:05:55Z** in the captured observation.
  Values were compared with direct node readings immediately before and after the
  HTTP requests. This was the real SSHDriver, not a simulator or test driver.
- Both HTTP responses use Cache-Control: no-store. Unreachable/invalid observations
  remain separate from down/zero-peer results. The app stays on Windows loopback.

## Stage 1 preservation

WireGuard configuration checksum, public key, peer list, file mode and tunnel address
matched their pre-installation values. Existing Linux firewall rule order, NAT, Docker
chains/policies, forwarding state and WSL NAT mode matched their baseline. Windows
IPv4 routes and Windows Defender rules matched their baseline. No Hyper-V firewall
command was used. The original Stage 1 report checksum is unchanged.

A new Stage 1 tunnel check, saved separately under tmp/stage3, passed after SSH and
Go integration: recent handshake, **3/3 gateway pings with 0% loss**, and increasing
receive/transmit counters. The original Stage 1 artifacts were not overwritten.
Monitoring SSH traffic itself travels through the tunnel and contributes to its counters.

The Windows monitoring key/config/known_hosts are under LOCALAPPDATA/SismulNet/ssh,
outside the workspace. The directory is user-only. Native Windows OpenSSH creates
private-key ACL entries for the owner and the privileged SYSTEM/Administrators accounts;
no other ordinary user is allowed. Private keys were not logged or stored in the project.
The original WireGuard client key/config was not changed.

## Repeat the demo

The current app process is recorded in tmp/stage3/app.pid and remains running. To start
a new instance later, first stop only the existing SismulNet process after checking its
executable path, then run in PowerShell:

```powershell
cd C:\sismul-net
$env:SISMULNET_SSH_TARGET = 'sismul-local-status'
$env:SISMULNET_SSH_CONFIG = Join-Path $env:LOCALAPPDATA 'SismulNet/ssh/config'
$env:SISMULNET_NODE_REGION = 'Local WSL2 prototype'
go run .
```

Open http://127.0.0.1:8080 or request /api/node. In another PowerShell session:

```powershell
$config = Join-Path $env:LOCALAPPDATA 'SismulNet/ssh/config'
ssh -F $config -T sismul-local-status status
ssh -F $config -T sismul-local-status id # expected exit 2
```

Public evidence is in tmp/stage3/dashboard-status.json, dashboard-verification.json,
ssh-verification.json, installed-inspection.json and tunnel-verification.txt. The live
private key is never needed for the demonstration output. The status-only key cannot
perform provisioning or revoke operations.

Stage 2 Internet egress, cold-boot/WSL restart behavior, external VPS/Singapore deployment,
authentication and real web device provisioning remain unverified/deferred. This local
monitoring path depends on the VPN: if the tunnel is down, SSH monitoring is unreachable.
Do not broaden firewall permissions to hide that failure.
