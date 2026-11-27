# Proposal status

Checklist against the original proposal *Platform Manajemen Jaringan Privat
Multi-Region Berbasis VPS dan VPN (SismulNet)*. Last updated 27 November 2026.
Evidence is in [FINAL_VERIFICATION.md](FINAL_VERIFICATION.md).

**Status values**

- **Live.** Verified on the Windows control plane,
  PostgreSQL 17 and the Ubuntu 24.04 WSL2 WireGuard node, with real traffic.
- **Local.** Verified by automated tests against a real PostgreSQL
  server and real kernel WireGuard in isolated namespaces, or by validators, but not
  on a public VPS.
- **Blocked.** Waiting on the external infrastructure listed below.

## A-B. Overview and goals

| Requirement | Status | Notes |
|---|---|---|
| Web management layer on WireGuard (no new VPN protocol) | Live | |
| Usable from desktop and phone browsers | Live (desktop) / Local (phone layout) | Responsive layout verified in a browser at 1280 px and 390 px (iPhone 12 Pro). Reaching it *from a physical phone* needs the public TLS deployment: **Blocked** on a VPS + domain. |
| Control plane / data plane separation; client traffic never via control plane | Live | Client traffic exits through the node's NAT; the control plane only manages. |
| Real tunnels on a real server, not CRUD only | Live | Full-tunnel web-issued client: HTTPS + DNS through WireGuard/NAT, 2.3 MB transferred. |
| Multimedia: interactive dashboard, region visualisation, charts, device icons, QR code, activity/error indicators | Live | Topology SVG, region cards, transfer bar chart, icons, QR, pulse indicators, HTMX status. |
| About page with members and supervisor | Live | The supervisor field shows a placeholder until the team provides a name (`supervisorName` in `web.go`). |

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
| Lost config → revoke and recreate (no re-download) | Live |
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
| Idempotent `provision-node.sh` (packages, key, forwarding, wg0, NAT/firewall, accounts, helper, persistence) | Live on WSL (second run changed nothing); fresh-VPS run **Blocked** on a VPS |
| Per-region subnets 10.8.1/2/3.0/24, partial unique indexes, transactional allocation | Live (10.8.1.0/24) / Local (multi-region tests) |
| Nodes store no user data; metadata-only monitoring | Live |

## C.g-h. Database and interface

| Requirement | Status |
|---|---|
| Tables users, sessions, devices, nodes, peers, audit_log (+ drift_removals) and constraints | Live (schema v3, migrated from v1 with data preserved) |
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
| Node reboot loses runtime peers → restored | Live (boot-time `restore` + reconciler) |
| Peer without record → drift list, not deleted | Live |
| Control plane restart keeps state | Live |

## D. Construction stages and deployment

| Requirement | Status |
|---|---|
| Stages 1-4 (design, control plane with FakeDriver, real node, reconciler) | Live |
| Stage 5: Frankfurt and Virginia nodes | **Blocked**: no VPS. Code, schema, env templates (`deploy/nodes/`), management-tunnel and SSH templates are ready; adding a region needs only configuration. |
| Stage 6: hardening, QR, visualisation, attribution, desktop/mobile UI, functional tests | Live (supervisor name pending) |
| Caddy + TLS + systemd deployment | Local: Caddyfile validated by Caddy, units validated by systemd. **Blocked**: control-plane VPS and a domain name. |
| Documentation: run, migrate, add node, provision, backup/restore, state vs activity | Done: [DEPLOYMENT.md](DEPLOYMENT.md), [DEMO.md](DEMO.md), README |

## Remaining external requirements

1. **Three Ubuntu VPS** (Singapore, Frankfurt, Virginia) with UDP 51820 open, plus a
   **control-plane VPS**. Once the team rents the servers, follow sections 1 and 2 of DEPLOYMENT.md.
2. **A domain name** pointing at the control-plane VPS (for Caddy's certificate and
   phone access).
3. **The supervisor's name** for the About page.

Historical stage reports (`STAGE*`, `DEVICE_*`, `CLIENT_TEST_*`, `SETUP.md`) describe the
earlier prototype and its `scripts/ubuntu` helpers, which were replaced by
`scripts/node` (see Git history before commit `20647f8`).
