# Deviations from the proposal

Where the built system differs from the proposal *Platform Manajemen Jaringan Privat
Multi-Region Berbasis VPS dan VPN (SismulNet)*, and why. Use this list so the final
report describes what was actually built and demonstrated.

## Infrastructure

| Proposal | Built | Reason |
|---|---|---|
| Three rented VPSs: Singapore, Frankfurt, Virginia | Three Azure for Students VMs, **Tokyo** (`tyo-1`, 10.8.2.0/24), **Auckland** (`akl-1`, 10.8.3.0/24) and **Seoul** (`sel-1`, 10.8.4.0/24), plus the local WSL2 node **Indonesia (lokal)** (`local-1`, 10.8.1.0/24) | The student subscription allows only five Asia-Pacific regions. Tokyo and Auckland use free VM sizes; Seoul costs about USD 15.50 a month from the student credit and runs only for the demonstration period. The code is region-agnostic: a region is one entry in the configuration. |
| Control plane on a VPS behind Caddy with a domain and TLS | Control plane on the Azure **Tokyo VM** behind Caddy, with a free `sslip.io` name and a Let's Encrypt certificate, reached through https://sismul-net.vercel.app/. Until 19 December it ran in a GitHub Codespace ([CODESPACE.md](CODESPACE.md)). | Runs 24 hours a day within the student credit, with no paid domain ([CONTROL_PLANE.md](CONTROL_PLANE.md)). |
| Control plane reaches nodes over the public internet | Management traffic goes through a dedicated WireGuard tunnel (`sn-mgmt`) that the control plane dials out; the nodes' SSH services listen only on their tunnel address. | The nodes' SSH is never exposed to the internet. The tunnel was first needed because a codespace has no public inbound address. |
| Public demonstration website | Public address **https://sismul-net.vercel.app/** | Vercel forwards every request to the real control plane on the Tokyo VM (`vercel.json`, `docs/CONTROL_PLANE.md`); it runs no code itself. The earlier simulated demonstration mode (`FakeDriver`) remains in the code for local use. | Vercel functions cannot run the reconcilers or reach the nodes, so Vercel serves only as the stable public address. |

## Implementation

| Proposal | Built | Reason |
|---|---|---|
| Go 1.27.x | Go **1.25.1** (`go.mod`) | The current stable toolchain when development started; no 1.27 feature is used. |
| nftables rules for NAT and peer isolation | **iptables / ip6tables** in `scripts/node/sismulnet-firewall` | Same rules; on Ubuntu 24.04 `iptables` is the nft backend (`iptables-nft`), so the kernel runs nftables either way. |
| QR code drawn in the browser with JavaScript | QR generated **on the server** as a PNG (`github.com/skip2/go-qrcode`) and embedded once in the response | No QR JavaScript library, a strict `script-src 'self'` CSP, and the private key never reaches client-side code. |
| `ssh_host_key` column in the `nodes` table | Host keys pinned in an OpenSSH `known_hosts` file with `StrictHostKeyChecking yes` | OpenSSH verifies the key itself; the schema diagram in the report should drop the column. |
| One `wgmgr` account; `AddPeer`, `RemovePeer`, `Dump` | Two restricted accounts per node: **`sismul-status`** (read-only status) and **`sismul-manage`** (peer changes), each forced to one command (`wg-peerctl`). Driver methods `Status`, `ApplyPeer`, `RemovePeer`, `RemoveDrift`. | Least privilege: monitoring credentials cannot change peers. |
| Reconciler ticker every 30-60 s | Configurable `reconcile_interval_seconds`: 3 s by default for the local node, 30 s on the Tokyo control plane. A change wakes the reconciler at once. | Fast feedback locally without polling remote VMs every 3 s. |
| Self-service registration and password recovery (not specified) | Admin-created accounts and admin password reset | See [POLICIES.md](POLICIES.md). |

## Added beyond the proposal

- Regenerate configuration: a device owner can replace a lost configuration. The old
  peer is revoked and a new key is issued in one transaction.
- Admin node actions: SSH connection test (verifies the pinned host key and the node's
  WireGuard key), immediate resync, and opening or closing a region for new devices.
- Device search, status and region filters, and pagination.
- A region map with live node health.
- Detection and admin-approved removal of peers that exist on a node but not in the
  database (drift).
- Full or split tunnel per device.

## Not demonstrated

These are listed in [PROPOSAL_STATUS.md](PROPOSAL_STATUS.md) with their status:

- A live backup and restore on a Linux control plane (verified on Windows only).
- A custom domain (the free `sslip.io` name and Vercel address are used instead).

The remote VM reboot (Seoul) and the third public region are now demonstrated; see
[LAPORAN_AKHIR.md](LAPORAN_AKHIR.md), section 4.
