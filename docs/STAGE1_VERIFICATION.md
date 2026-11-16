# Stage 1: real Windows-to-WSL verification

Verified at **2026-11-16T19:33:05.2325440Z** (UTC), 2026-11-17 local Bangkok date.
This is a real local tunnel, not a simulator or a Singapore deployment.

## Results

- WSL Ubuntu 24.04.4, WSL 2.5.10, kernel 6.6.87.2; wg0 at 10.8.1.1/24, UDP 51820.
- Official Windows WireGuard 1.1.1 MSI signature validated: WireGuard LLC.
  Installer returned success. Windows service `WireGuardTunnel$sismul-local` is running.
- Windows client 10.8.1.2/32 connects to the observed WSL endpoint 172.19.76.230:51820.
  This address is ephemeral; it was discovered, not invented or configured statically.
- Recent handshake observed on both ends; recorded Unix timestamp **1794857536**.
- Gateway ping: **3 sent, 3 received, 0% loss**, 3-15 ms during the final elevated check.
- During that check, Windows received bytes increased from 380 to 668, and sent
  bytes increased from 500 to 788. WSL received bytes increased from 1628 to
  1916, and sent bytes increased from 1140 to 1428.
- Windows route 10.8.1.0/24 uses sismul-local; the default IPv4 route remains on Wi-Fi.

## Scope and key preservation

The actual provisioning invocation used `--apply --tunnel-only`. Apt installed only
wireguard-tools: zero packages upgraded. Generated firewall helper contains only the two
approved INPUT accepts. Baseline comparison confirmed no removed/reordered existing
rules and no forwarding, NAT, Docker chain/policy, SSH or WSL NAT-mode changes. The
forwarding setting was already 1; this work did not change or persist it.

Windows Defender rule snapshots from the same host context compare identically. An
initial elevated snapshot rendered two Intel trademark labels with a different encoding;
recapturing in the original context confirmed no rule changes. No Hyper-V firewall
configuration command was applied; Hyper-V policy was not independently baselined.
WireGuard's temporary service-only WFP filters were separately approved before activation.

Repeating Ubuntu provisioning and peer addition preserved the full server configuration
and key, retained one peer and kept mode 0600. Client generation refused an overwrite.
The client config was moved without changing its contents/key, and verification was
repeated after the service restarted from the new location.

Server private material stays in /etc/wireguard/wg0.conf. Windows configuration is at
`%LOCALAPPDATA%/SismulNet/clients/sismul-local/sismul-local.conf`, outside the project,
readable by the current user and LocalSystem. No generated secret config remains in
the workspace. Private keys were not printed in diagnostic output.

## Repeat verification

In elevated Windows PowerShell while the tunnel is active:

```powershell
cd C:\sismul-net
ping.exe -n 3 10.8.1.1
.\scripts\windows\Verify-Tunnel.ps1
wsl -d Ubuntu -u root -- wg show wg0 latest-handshakes
wsl -d Ubuntu -u root -- wg show wg0 transfer
```

The Windows script requires a recent handshake, successful ping and increasing RX/TX
counters. It does not claim full Internet egress. The safe raw verification output is
in `tmp/stage1/windows-verification.txt`, with public counters/routes in
`tmp/stage1/windows-result.json`; firewall baselines are in the same ignored directory.

Stage 2 (forwarding/NAT and Internet egress) and Stage 3 (SSH and Go status integration)
remain unapproved and unapplied. The Go app still shows unconfigured until its SSH
observation path is approved and configured. Cold boot/WSL restart behavior and an
external VPS have not been verified.
