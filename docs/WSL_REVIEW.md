# WSL prototype: plan and proposed changes

Target: existing Ubuntu 24.04.4, WSL 2.5.10, kernel 6.6.87.2. No dedicated VM or VPS exists.
Keep NodeDriver and its restricted SSH implementation for later VPS migration.

Stage 1 has been approved, applied and [verified](STAGE1_VERIFICATION.md). Windows
activation additionally received approval for WireGuard's temporary service-only WFP
filters. Stage 3 is now approved and [verified](STAGE3_VERIFICATION.md); Stage 2 remains
pending. The original reviewed change set follows below.

## Read-only observations before provisioning

- WSL reports NAT mode. eth0 currently has 172.19.76.230/20, default gateway 172.19.64.1.
  Rediscover this address before setup and after restarts; it is not a fixed endpoint.
- Windows has a connected route for 172.19.64.0/20 through its WSL adapter. UDP
  reachability has not been verified.
- Docker owns filter/NAT chains. FORWARD defaults to DROP; INPUT defaults to ACCEPT.
  Only ip/ip6 filter/nat nftables tables were found. Preserve those policies and chains.
- IPv4 forwarding is already 1. Systemd runs. No wg0 configuration was found.
- The WireGuard kernel module file exists, but loading it remains untested.
  WireGuard tools, sshd and Windows WireGuard are absent.

Microsoft documents NAT addressing and the separate Hyper-V firewall in its
[WSL networking guide](https://learn.microsoft.com/en-us/windows/wsl/networking).
Try this topology first. No mirrored mode, portproxy, router forwarding, persistent Windows Defender/Hyper-V firewall
change or WSL restart is proposed. WireGuard's approved temporary WFP filters are
scoped to its own service and removed when its dynamic session closes. If UDP fails, inspect the blocking rule and review
the specific change rather than allowing all inbound traffic.

## Stage 1: handshake and gateway ping (approval pending)

Review `scripts/ubuntu/provision.sh --apply --tunnel-only`. It will:

- Install wireguard-tools, iptables, python3 and curl with apt.
- Create a private server key and root-only wg0 configuration: 10.8.1.1/24, UDP 51820.
  Starting wg0 loads kernel support and adds its subnet route.
- Add two INPUT accepts: UDP destination port 51820, and ICMP on wg0 from 10.8.1.0/24.
  It changes no default policy, Docker chain or existing rule.
- Install the firewall helper/service and wg-quick dependency drop-in; enable/start both
  services. Tunnel-only mode adds no FORWARD/NAT rules and writes no forwarding sysctl.
  It does not remove rules left by an earlier full setup.

Windows also needs the official WireGuard application/driver installed. Generate a
split client configuration, register only its public key at 10.8.1.2/32 on Ubuntu, then
import and activate it. Activation adds an adapter and a 10.8.1.0/24 route, with no DNS
override or replacement default Internet route. Installation/activation were approved for Stage 1.
No SSH access changes are needed for this first stage: use the existing WSL console.

After approval, from the repository in PowerShell:

```powershell
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/ubuntu/provision.sh --apply --tunnel-only
wsl -d Ubuntu -u root -- wg show wg0 public-key
wsl -d Ubuntu -- ip -4 -brief address show eth0
# Substitute the observed eth0 IPv4 and actual server PUBLIC key:
.\scripts\windows\New-Client.ps1 -Endpoint 'NODE_REACHABLE_IPV4:51820' -ServerPublicKey 'SERVER_PUBLIC_KEY'
wsl -d Ubuntu -u root -- python3 /mnt/c/sismul-net/scripts/ubuntu/wg-peerctl add 'CLIENT_PUBLIC_KEY' 10.8.1.2
```

Import `%LOCALAPPDATA%/SismulNet/clients/sismul-local/sismul-local.conf`, then activate `sismul-local` only after
approval. In elevated PowerShell, generate traffic before checking the handshake:

```powershell
ping.exe -n 3 10.8.1.1
.\scripts\windows\Verify-Tunnel.ps1
wsl -d Ubuntu -u root -- wg show wg0 latest-handshakes
wsl -d Ubuntu -u root -- wg show wg0 transfer
```

A successful gateway ping, a recent nonzero handshake for the registered client, and
increasing byte counters on both sides were observed; see the verification report.
Ubuntu verify.sh checks forwarding too; reserve it for stage 2. Never print private keys
or run configuration generation under tracing/transcription.

## Stage 2: IPv4 Internet egress (separate review)

Full provisioning adds scoped FORWARD accepts ahead of Docker's hooks, a 10.8.1.0/24
MASQUERADE rule through eth0, and a persistent forwarding setting. Preserve Docker's
rules and default policy. Review this and Windows full routing/DNS activation separately.
Windows and WSL share outbound NAT: matching public IPs alone is insufficient. Check
Windows routes, WireGuard transfer deltas and the specific WSL forwarding/NAT counters.
If Windows full routing interferes with WSL egress, return to the verified split tunnel
and investigate before further changes. Internet egress remains unverified.

## Stage 3: Go status command (separate SSH review)

Review openssh-server installation, listening address/port and Windows-to-guest access
before enabling it. Verify the host fingerprint through WSL. Install the forced-command
status account with a separate SSH key; confirm `status` works and `id` fails. Point
SISMULNET_SSH_TARGET at that verified alias. The web app gets no general administrative
shell or peer-add permission.

Later VPS migration changes the endpoint, server key, verified SSH alias and operator
labels. Repeat handshake and egress verification there. WSL success cannot establish
Singapore location, Internet inbound reachability or VPS reboot behavior.
