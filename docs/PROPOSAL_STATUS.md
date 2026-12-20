# Proposal status

Checklist against the original proposal *Platform Manajemen Jaringan Privat
Multi-Region Berbasis VPS dan VPN (SismulNet)*. Last updated 20 December 2026.
Evidence is in [FINAL_VERIFICATION.md](FINAL_VERIFICATION.md) (local, 27 November) and
[CODESPACE.md](CODESPACE.md) (remote, 19 December).

**Status values**

- **Live.** Verified on the Windows control plane,
  PostgreSQL 17 and the Ubuntu 24.04 WSL2 WireGuard node, with real traffic.
- **Local.** Verified by automated tests against a real PostgreSQL
  server and real kernel WireGuard in isolated namespaces, or by validators, but not
  on a public VPS.
- **Remote.** Verified on 19 December 2026 with the demonstration control plane in a
  GitHub Codespace and Azure Ubuntu 24.04 nodes in Tokyo (10.8.2.0/24) and Auckland
  (10.8.3.0/24), joined by Seoul (10.8.4.0/24) the same day; see
  [CODESPACE.md](CODESPACE.md). The regions differ from the proposal (Singapore,
  Frankfurt, Virginia) because the student cloud subscription allows only Asia-Pacific
  regions; the code is region-agnostic.
- **Blocked.** Waiting on the external infrastructure listed below.

## A-B. Overview and goals

| Requirement | Status | Notes |
|---|---|---|
| Web management layer on WireGuard (no new VPN protocol) | Live | |
| Usable from desktop and phone browsers | Live (desktop) / Local (phone layout) | Responsive layout verified in a browser at 1280 px and 390 px (iPhone 12 Pro). Remote: on 19 December a physical Android phone used the app over HTTPS through the codespace URL, created a device and connected through Tokyo. Permanent public address since 19 December: https://sismul-net.vercel.app/ (`docs/CONTROL_PLANE.md`). |
| Control plane / data plane separation; client traffic never via control plane | Live | Client traffic exits through the node's NAT; the control plane only manages. |
| Real tunnels on a real server, not CRUD only | Live | Full-tunnel web-issued client: HTTPS + DNS through WireGuard/NAT, 2.3 MB transferred. |
| Multimedia: interactive dashboard, region visualisation, charts, device icons, QR code, activity/error indicators | Live | Topology SVG, region cards, transfer bar chart, icons, QR, pulse indicators, HTMX status. |
| About page with group members and course lecturer | Live | Lists the makers of the website under "Pembuat website", including the course lecturer Wikky Fawwaz Al Maki. |

## C.a-b. Actors, authentication, sessions, authorization

| Requirement | Status |
|---|---|
| User and admin roles, same app, different menus | Live |
| Email + password, bcrypt (proposal: Argon2id **or** bcrypt) | Live |
| Server-side PostgreSQL sessions; HttpOnly + SameSite cookie; Secure behind TLS | Live (HttpOnly/SameSite); Secure is a config switch for the TLS proxy (Local, validated Caddyfile) |
| Gin middleware for sessions and admin-only routes | Live |
| CSRF on forms and HTMX (header) + cross-origin protection | Live |
| In-memory login rate limiting | Live |
| Account deactivation keeps history, revokes peers, ends sessions | Live |
| Password change; command-line admin bootstrap and reset | Live |

## C.c-d. Device lifecycle and reconciliation

| Requirement | Status |
|---|---|
| Add device (name, type, region); handler writes `pending` only | Live |
| Non-blocking wake signal + ticker fallback | Live |
| Device private key never stored; config + QR only in a `no-store` response | Live |
| Lost config → revoke and recreate (no re-download) | Live. Since 19 December also one step: **Buat konfigurasi baru** revokes the old peer and issues a new key in one transaction (Local: PostgreSQL test). |
| Reconciler applies, verifies, sets `active`/`applied_at`; failures keep `pending`, `attempts`, `last_error` | Live (incl. node down during restart rehearsal) |
| Revoke → `revoking` → `revoked` after node confirms; tombstones kept | Live |
| Provisioning state vs activity (never seen / active recently / inactive), configurable window | Live |
| One reconciler goroutine per node, single writer | Live (one node) / Local (two regions in one database) |
| Unmanaged drift reported, never auto-deleted | Live |
| Explicit admin-authorised drift removal, protected peers refused | Live (throwaway peer removed; management peer refused and kept) |
| Periodic `pg_dump` backup | Live (Windows script; restore verified) / Local (Linux timer validated with `systemd-analyze`) |

## C.e-f. NodeDriver, restricted SSH, wg-peerctl, provisioning

| Requirement | Status |
|---|---|
| NodeDriver interface: FakeDriver, SSHDriver (AgentDriver = future work, as in the proposal) | Live |
| Restricted SSH: dedicated accounts, forced commands, pinned host keys, no general shell | Live |
| SSH reachable only from the control plane | Live (listeners on the tunnel gateway, `AllowUsers …@.2`) |
| `wg-peerctl` in Go with wgctrl, input validation, JSON dump, CAP_NET_ADMIN, **no sudo** | Live (sudo rules removed from the node) |
| Idempotent `provision-node.sh` (packages, key, forwarding, wg0, NAT/firewall, accounts, helper, persistence) | Live on WSL (second run changed nothing); Remote: fresh runs on Tokyo (ARM), Auckland (x86) and Seoul (x86), `verify-node.sh` all PASS; a second run on Seoul changed nothing |
| Per-region subnets 10.8.1/2/3.0/24, partial unique indexes, transactional allocation | Live (10.8.1.0/24) / Local (multi-region tests) |
| Nodes store no user data; metadata-only monitoring | Live |

## C.g-h. Database and interface

| Requirement | Status |
|---|---|
| Tables users, sessions, devices, nodes, peers, audit_log (+ drift_removals) and constraints | Live (schema v3, migrated from v1 with data preserved). Migration 004 adds `nodes.accepting` (Local). |
| html/template + HTMX polling + HTMX revoke without reload | Live (checked in a real browser) |
| Bootstrap 5 + HTMX vendored and embedded (`go:embed`), single binary | Live |
| User dashboard, admin dashboard (node status, reconcile errors, drift, peers per node, audit) | Live |
| Indonesian web interface, including statuses and form feedback | Live |

## C.i. Network security and privacy

| Requirement | Status |
|---|---|
| nftables/iptables client separation; peer isolation | Live (peer-to-peer blocked) |
| No access to node services, localhost or private RFC1918 networks | Live (SSH ports and private gateway blocked from a client) |
| Forwarding only to the Internet | Live (NAT counter evidence) |
| Explicit IPv6 policy | Live: full-tunnel clients route `::/0` into the tunnel; the node drops IPv6 from clients |
| DNS in client configuration | Live (DNS through the tunnel) |
| Secrets outside tables/logs; restricted files | Live |
| No DPI, no traffic content stored | Live |

## C.j. Overall flows, recovery, V1 success criteria

| Requirement | Status |
|---|---|
| Create → config → connect → traffic through node → correct status → revoke | Live |
| Node unreachable: revoking/pending retried | Live |
| Node reboot loses runtime peers → restored | Live (boot-time `restore` + reconciler). Remote on 19 December: the Seoul VM was restarted through Azure with an active app-created device; the peer was back on `wg0` within the first minute of uptime, all 19 `verify-node.sh` checks passed, the control plane saw it again, and a revoke afterwards removed it. |
| Peer without record → drift list, not deleted | Live |
| Control plane restart keeps state | Live |

## D. Construction stages and deployment

| Requirement | Status |
|---|---|
| Stages 1-4 (design, control plane with FakeDriver, real node, reconciler) | Live |
| Stage 5: more regions on public VPS | Remote: three public regions, Tokyo, Auckland and Seoul, managed from one control plane. On Seoul a device created through the app became active on the node and was removed on revoke. Earlier: Tokyo and Auckland managed from one control plane through the management tunnel; a device added through the app appeared as a peer on Tokyo, and one added through the `app.github.dev` URL appeared on Auckland; both were removed on revoke, and a cross-site revoke was refused (403). On 19 December an Android phone connected through Tokyo: the device was created in the phone's browser through the `app.github.dev` URL, the QR code imported into the WireGuard app, and with the full tunnel on, ifconfig.me showed Tokyo's address 130.33.99.47 and YouTube served the Japan charts; the node counted 5.1 MB to the phone and 1.7 MB from it. Reconciler interval 30 s there (`reconcile_interval_seconds`). |
| Stage 6: hardening, QR, visualisation, attribution, desktop/mobile UI, functional tests | Live |
| Caddy + TLS + systemd deployment | Remote: since 19 December the control plane runs 24/7 on the Tokyo VM under systemd, PostgreSQL local, Caddy with a Let's Encrypt certificate for `130-33-99-47.sslip.io`, daily backup timer; Vercel forwards https://sismul-net.vercel.app/ to it. Through that address a device on each of Tokyo, Auckland and Seoul went active and was revoked, and a cross-site revoke was refused (403). See `docs/CONTROL_PLANE.md`. |
| Documentation: run, migrate, add node, provision, backup/restore, state vs activity | Done: [DEPLOYMENT.md](DEPLOYMENT.md), [DEMO.md](DEMO.md), README, user and admin guide [MANUAL.md](MANUAL.md) |
| Account and data policies (registration, forgotten password, retention) | Done: [POLICIES.md](POLICIES.md) |
| Differences from the proposal, for the final report | Done: [DEVIATIONS.md](DEVIATIONS.md) |

## Checklist items added on 19 December

Gaps from the master checklist, closed after the repository audit. **Local** here means
covered by automated tests against a real PostgreSQL server (in the codespace) with the
FakeDriver; the admin node test uses the same `Status` call that is Remote-verified on
Tokyo and Auckland.

| Item | Status |
|---|---|
| Regenerate a device's configuration (owner only; an admin gets 403) | Local |
| Admin: open or close a region for new devices; closed regions keep reconciling | Local |
| Admin: SSH connection test (pinned host key, WireGuard up, node key matches the database) | Local |
| Admin: resync now; last sync time on each region card | Local |
| Device search, status and region filters, 20 per page, kept across HTMX polling | Local |
| Region map with live node health (coordinates from the configuration) | Local |
| `go mod tidy`: direct dependencies no longer marked `// indirect` | Done |
| Android one-tap app with automatic failover (`android/`, JSON API `/api/app/*`) | API Remote: live on sismul-net.vercel.app, tests pass. APK built by GitHub Actions (workflow *Android app*). Tested on an Android phone on 2026-12-20 with app 1.2: one tap connects to Tokyo, websites and YouTube see Japan (IP 130.33.99.47), and the phone stayed on Tokyo with no false failover to Auckland. |
| Windows one-click app (`cmd/sismulnet-desktop`, drives WireGuard for Windows) | Tested on a Windows PC on 2026-12-20: one click connected through Tokyo, websites and Google saw Japan (IP 130.33.99.47), the dashboard showed "PC Tokyo" as Terdaftar and Baru aktif, and disconnecting removed the tunnel. EXE built by GitHub Actions (workflow *Windows app*). Failover on the PC uses the same rule as the phone app but was not triggered in this test. |

## Remaining external requirements

None. The control plane runs on the Tokyo VM (Azure free size) and the public address
is https://sismul-net.vercel.app/; the certificate uses the free `sslip.io` name for
Tokyo's IP, so no domain was bought. Seoul is paid from student credit and is planned
to be deleted after the demonstration month.

Historical stage reports in `docs/arsip/` (`STAGE*`, `DEVICE_*`, `CLIENT_TEST_*`, `SETUP.md`) describe the
earlier prototype and its `scripts/ubuntu` helpers, which were replaced by
`scripts/node` (see Git history before commit `20647f8`).
