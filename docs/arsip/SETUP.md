> **Superseded.** This describes the first prototype and its retired `scripts/ubuntu`
> helpers. Use [DEPLOYMENT.md](../DEPLOYMENT.md) and `scripts/windows/Configure-NodeAccess.ps1`.

# Windows -> self-hosted Ubuntu setup and verification

## 0. Current target: existing WSL2 Ubuntu

Use the existing Ubuntu 24.04.4 WSL2 instance for the initial prototype. The earlier
choice of a dedicated machine is superseded; no dedicated VM or VPS exists.
Read [WSL_REVIEW.md](WSL_REVIEW.md) for the observed topology, staged setup and the
concrete changes awaiting approval. The rest of this runbook covers commands shared
with a later dedicated node or VPS; SSH is needed for application integration, not for
the first Windows-to-WSL handshake.

Use the current WSL eth0 IPv4 as the first endpoint, obtained from `ip -4 -brief address`.
Do not pick Docker bridge addresses from `hostname -I`, assume the address is stable,
or change .wslconfig, Windows firewall, NAT mode or port forwarding without review.
Recheck the address after a WSL restart. No geographic location is inferred.

## 1. Gather details and establish trusted SSH

You need an Ubuntu 22.04/24.04 physical machine or VM, a Windows-reachable LAN/VM IPv4, an admin SSH account with sudo,
an existing SSH key and access to the local VM/physical console. No VPS exists or is assumed. Check `10.8.1.0/24` does not overlap a local LAN or another VPN.
Keep your current SSH session and local VM/physical console available throughout setup.

Add an admin alias to `$HOME/.ssh/config` (replace placeholders):

```sshconfig
Host sismul-local-admin
    HostName NODE_REACHABLE_IPV4
    User ubuntu
    Port 22
    IdentityFile ~/.ssh/YOUR_ADMIN_KEY
    IdentitiesOnly yes
    StrictHostKeyChecking yes
```

Obtain the host Ed25519 fingerprint via the local VM/physical console:

```bash
sudo ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
```

On Windows, fetch the candidate public host key and compare fingerprints exactly:

```powershell
ssh-keyscan -t ed25519 -p 22 NODE_REACHABLE_IPV4 | Set-Content -Encoding ascii "$env:TEMP/sismul-hostkey.pub"
ssh-keygen -lf "$env:TEMP/sismul-hostkey.pub"
# ONLY after it matches the independently obtained console fingerprint:
Get-Content "$env:TEMP/sismul-hostkey.pub" | Add-Content -Encoding ascii "$HOME/.ssh/known_hosts"
.\scripts\windows\Test-Ssh.ps1 -Target sismul-local-admin
```

`ssh-keyscan` alone does not authenticate a host. Never use StrictHostKeyChecking=no.
For a nonstandard SSH port, adjust config and scan port consistently.

Before provisioning, inspect existing firewall and networking using the admin session:

```bash
sudo ufw status
sudo iptables-save
sudo nft list ruleset  # if nft is installed
ip -4 route
sudo ss -lntp
```

## 2. Review and approve live changes, then provision

**Explicit owner approval is required before executing this section on an Ubuntu node.**
For WSL, start with the tunnel-only stage in WSL_REVIEW.md. The full command below
adds forwarding/NAT and needs its own review.
Review `scripts/ubuntu/provision.sh`. It installs packages, enables IPv4 forwarding,
creates wg0 (10.8.1.1/24), opens UDP 51820, allows tunnel gateway ICMP and forwarding
between wg0 and WAN, adds IPv4 MASQUERADE, and enables persistent systemd services.
It preserves server keys on rerun, checks before adding each rule, and does not alter
SSH settings, default firewall policies, or existing firewall rules. It refuses active
UFW/firewalld or custom native nftables tables: those need reviewed integration.
Do not disable a firewall merely to pass that check. Run only on a reviewed demo Ubuntu node;
custom drop rules can still override accepts. This is additive VPN setup, not a host
firewall hardening policy. WAN interface is detected during provisioning; rerun after
approved network interface changes. Interrupted provisioning can be rerun.

For a LAN or bridged VM, no router port-forward is needed when Windows can reach the
node directly. Review any VM/host firewall changes separately; retain existing SSH access.
For a future public VPS, also approve provider inbound UDP 51820 without replacing SSH
rules. This script cannot configure a router, hypervisor or provider firewall. Confirm a
second SSH session works after provisioning.

```powershell
scp -o StrictHostKeyChecking=yes -r scripts/ubuntu sismul-local-admin:~/sismulnet-ubuntu
ssh -t -o StrictHostKeyChecking=yes sismul-local-admin
```

Inside that admin session, **after approval**:

```bash
sudo bash ~/sismulnet-ubuntu/provision.sh --apply
sudo wg show wg0 public-key
sudo systemctl status wg-quick@wg0 --no-pager
sudo systemctl status sismulnet-firewall --no-pager
```

Record only the server PUBLIC key. The private key remains in `/etc/wireguard/wg0.conf`
(mode 0600). Never `cat` that file into logs. Services automatically load the same key,
peers and firewall rules on reboot. Reboot verification is a separate approved live step.

## 3. Generate the Windows client and apply its public key

Install WireGuard from https://www.wireguard.com/install/ . In Windows PowerShell:

```powershell
.\scripts\windows\New-Client.ps1 -Endpoint 'NODE_REACHABLE_IPV4:51820' -ServerPublicKey 'SERVER_PUBLIC_KEY'
```

This makes `%LOCALAPPDATA%/SismulNet/clients/sismul-local/sismul-local.conf`, readable by the current Windows user and LocalSystem, with a new
client key, `10.8.1.2/32`, split route `10.8.1.0/24`, MTU 1380 and keepalive 25 seconds.
It prints only the client PUBLIC key. It refuses an existing output directory so existing
keys are never overwritten. Choose a different directory for additional clients, and
allocate a different IP for each. Do not run under PowerShell transcription.
The key generator uses Go crypto/rand and standard X25519; no third-party crypto library.

On Ubuntu, add that public key with the root operator helper (changes only VPN peers,
not the firewall or SSH settings). Keep the copied directory owned by your admin account:

```bash
sudo python3 ~/sismulnet-ubuntu/wg-peerctl add 'CLIENT_PUBLIC_KEY' 10.8.1.2
```

It validates keys/IPs, rejects duplicate address allocations, locks peer edits, atomically
persists mode-0600 config and syncs live WireGuard without restarting the interface.
Repeat the same command safely if interrupted. If live apply fails, configuration remains
persisted: repair/start wg0 and rerun to reconcile. It does not claim success on apply failure.

In WireGuard for Windows, import `%LOCALAPPDATA%/SismulNet/clients/sismul-local/sismul-local.conf`, activate `sismul-local`, then run:

```powershell
ping.exe 10.8.1.1
# Elevated PowerShell:
.\scripts\windows\Verify-Tunnel.ps1
```

## 4. Verify Internet IPv4 egress

Once split routing works, deactivate the tunnel, edit its client `AllowedIPs` to
`0.0.0.0/0`, and add `DNS = 1.1.1.1` in `[Interface]`. This preserves the registered key.
Alternatively generate a new configuration in a NEW directory using `-FullTunnel`,
then register its NEW public key with a different unused IP (`-Address 10.8.1.3`).
Do not replace a registered key without updating the server peer.

For local NAT/LAN nodes, the external IPv4 commonly equals the Windows host's public
IPv4 even before VPN activation. Thus equal public IPs alone cannot prove routing through
the node. Obtain `EXPECTED_NODE_EGRESS_IPV4` on Ubuntu using `curl -4 https://api.ipify.org`.
Also verify the Windows tunnel route and the node's forwarding/NAT counters increase
while Windows sends traffic:

```powershell
Get-NetRoute -AddressFamily IPv4 | Where-Object InterfaceAlias -eq 'sismul-local'
```

```bash
sudo iptables -L FORWARD -n -v
sudo iptables -t nat -L POSTROUTING -n -v
# Note counters before/after the Windows HTTPS request.
```

Reactivate and run elevated:

```powershell
.\scripts\windows\Verify-Tunnel.ps1 -ExpectedNodeEgressIPv4 EXPECTED_NODE_EGRESS_IPV4 -FullTunnel
& "$env:ProgramFiles/WireGuard/wg.exe" show sismul-local latest-handshakes
& "$env:ProgramFiles/WireGuard/wg.exe" show sismul-local transfer
```

This must show a nonzero handshake within 180 seconds, successful gateway ping,
DNS resolution and an HTTPS IPv4 egress result matching the node outbound IPv4. If the
provider uses a separate outbound NAT IP, independently confirm and use that expected IP.
This milestone supports IPv4 only. IPv6 egress/privacy is not verified or promised;
`0.0.0.0/0` does not configure an IPv6 tunnel. A handshake alone does not prove Internet egress.

On Ubuntu while the Windows tunnel is active:

```bash
sudo bash ~/sismulnet-ubuntu/verify.sh 'CLIENT_PUBLIC_KEY'
sudo wg show wg0 latest-handshakes
sudo wg show wg0 transfer
sudo iptables -t nat -L POSTROUTING -n -v
```

Capture these public-key/traffic results with UTC timestamps for the demonstration.
Do not use `wg show ... dump` or `wg showconf` in reports because they include secrets.

## 5. Enable real read-only Go status

Stage 3 is approved, applied and [verified](STAGE3_VERIFICATION.md). Read [STAGE3_REVIEW.md](STAGE3_REVIEW.md)
for the exact SSH installation, listener, account/sudo permissions and tests. It proposes
an isolated status-only listener at 10.8.1.1:2222 through the working tunnel, with no
firewall or WireGuard configuration changes. Its original approval and mask rollback are recorded in the Stage 3 documents.

After that approval, from the repository in Windows PowerShell:

```powershell
.\scripts\windows\Configure-Monitoring.ps1 -Apply
go run .
```

The setup uses a separate key, SSH config and pinned known_hosts under LOCALAPPDATA.
In a new PowerShell session, set SISMULNET_SSH_TARGET to sismul-local-status and
SISMULNET_SSH_CONFIG to the dedicated config path documented in STAGE3_REVIEW.md.
The web app remains on Windows loopback and has no general administrator SSH access.

Dashboard observations include interface/service state, peer count, latest handshake
in UTC and per-peer traffic counters. Unknown data is labeled not observed. SSH or
host-trust failure becomes unreachable; invalid node output becomes error. A recent
handshake is activity evidence, not proof of Internet egress. Because monitoring uses
the VPN in this prototype, a down tunnel also makes monitoring unreachable.

## Troubleshooting and recovery

- No handshake: confirm endpoint/key pair, active Windows interface, inbound UDP 51820
  in router/VM/provider firewall and host firewall. TCP Test-NetConnection cannot prove UDP reachability.
- Handshake but no ping: verify addresses, peer AllowedIPs /32 and ICMP rules; check subnet overlap.
- Ping but no Internet: verify IPv4 forwarding, MASQUERADE counters, WAN interface,
  provider egress policy and full-tunnel client route. DNS-only failure: check DNS server.
- SSH fails: retain existing session; use local VM/physical console. Do not bypass host verification.
- MTU trouble: test smaller packets; client currently uses 1380 as a conservative demo value.
- Stop VPN with `sudo systemctl disable --now wg-quick@wg0`. Firewall rules and forwarding
  intentionally remain until reviewed removal: blindly restoring a snapshot may damage
  concurrent rules. Review exact rules in `/usr/local/libexec/sismulnet-firewall`, remove
  only matching rules with `iptables -D` (and `-t nat` for NAT), disable its systemd service,
  remove its unit/drop-in, and restore forwarding only if no other service needs it.
  These are live routing/firewall changes and require approval too. Never flush rules.

The runbook follows the official [WireGuard quick start](https://www.wireguard.com/quickstart/)
and [Ubuntu wg-quick manual](https://manpages.ubuntu.com/manpages/noble/man8/wg-quick.8.html).


## Later: replace the local node with a Singapore VPS

Provision the real VPS only after it exists and its changes are approved. Use its real
endpoint/server public key for a new client config; set up its restricted SSH alias and
verify a real handshake and egress again. Configure the control plane without code edits:

```powershell
$env:SISMULNET_SSH_TARGET = 'YOUR_VERIFIED_VPS_STATUS_ALIAS'
$env:SISMULNET_NODE_NAME = 'sgp-1'
$env:SISMULNET_NODE_REGION = 'Singapore' # only when the real region is confirmed
 go run .
```

By default the node is `local-1`, `Self-hosted Ubuntu (location unverified)`. Name and region
are operator labels, not geolocation measurements. Local VM tests never establish VPS,
Singapore-region or public-Internet inbound reachability.
