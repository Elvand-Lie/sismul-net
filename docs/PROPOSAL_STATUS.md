# Proposal status

How the implementation compares with the proposal *Platform Manajemen Jaringan Privat
Multi-Region Berbasis VPS dan VPN (SismulNet)*. Last updated 27 November 2026.

Evidence levels used below:

- **Live**: verified earlier on the real WSL2 node (see the linked reports).
- **Tested**: automated tests against a real PostgreSQL 17 server (throwaway schema)
  with the in-memory FakeDriver, plus a manual HTTP run of the binary in simulated mode.
  Not yet run against the live database or node.
- **Template**: written but not installed or run.
- **Open**: not implemented, usually because it needs infrastructure or a separate approval.

## Control plane (proposal C.a, C.b, C.h)

| Requirement | Status |
|---|---|
| Go + Gin, html/template, HTMX, Bootstrap 5, pgx | Tested. Bootstrap 5.3.3 and HTMX 2.0.4 are vendored and embedded with `go:embed`. |
| Email/password login, bcrypt hashes | Tested (bcrypt cost 12; the proposal allows Argon2id or bcrypt). |
| Server-side sessions in PostgreSQL, HttpOnly/SameSite cookies | Tested. Only a SHA-256 of the token is stored. `Secure` is a config switch for a TLS proxy, because the prototype is plain HTTP on loopback. |
| User/admin roles, middleware, admin-only pages | Tested. Users see only their devices (others get 404). |
| CSRF for forms and HTMX (header) | Tested. Plus Go's cross-origin protection and a strict CSP. |
| In-memory login rate limit | Tested: 5 failures per IP+email, 20 per IP, 15 minutes. Failed logins are audited. |
| Account deactivation keeps history, revokes peers | Tested: sessions deleted, live peers set to `revoking`, reconciler removes them. |
| About page with members and supervisor | Done. **Supervisor name still missing** (`supervisorName` in `web.go`). |
| User dashboard: devices, region, provisioning, activity, handshake, actions | Tested, with HTMX auto-refresh. |
| Admin dashboard: node status, reconcile errors, drift, peers per node, audit log | Tested. |
| Multimedia: region cards, topology diagram, transfer chart, device icons, QR code, activity indicators | Tested. Charts are server-rendered SVG (metadata only). |
| Desktop and mobile layout | Responsive Bootstrap layout. Not checked on a physical phone: the app is loopback-only. |

## Device lifecycle and reconciliation (C.c, C.d, C.g)

| Requirement | Status |
|---|---|
| Handler writes `pending`, wake signal, ticker fallback | Live + Tested. |
| Private key never persisted; config/QR only in a `no-store` response | Live (config) + Tested (QR is an in-memory data URL, never a separate URL). |
| Reconciler: one goroutine per node, Dump/diff/apply/remove, `last_error`, `attempts` | Live + Tested. Ticker is 3 s (proposal: 30–60 s) for a responsive demo. |
| `revoking` → `revoked` only after the node confirms removal, tombstones kept | Live + Tested. |
| Unmanaged drift reported, never auto-deleted | Live + Tested. |
| Explicit admin action to remove drift | **Open.** The node helper refuses unmanaged peers by design; removing them needs a reviewed helper change on the node. |
| Partial unique indexes, transactional allocation | Live + Tested (concurrency test). |
| Separate subnet per region (10.8.1/2/3.0/24) | Tested with simulated regions; the real node uses 10.8.1.0/24. |
| Transfer counters and latest handshake stored per peer | Tested (counters are new in schema v2). |
| Periodic `pg_dump` backup | Script tested against a throwaway database; Windows schedule and VPS timer are Template. |

## Node side (C.e, C.f, C.i)

| Requirement | Status |
|---|---|
| NodeDriver with FakeDriver and SSHDriver | Live + Tested. FakeDriver is now also a `driver: "fake"` development mode. AgentDriver remains future work. |
| Restricted SSH, forced command, pinned host keys | Live (separate status and management identities). |
| `wg-peerctl` as a Go binary using wgctrl with CAP_NET_ADMIN | **Open.** The verified helpers are Python scripts run through a narrow sudo rule. Replacing them changes the live node and needs approval. |
| Idempotent provisioning script | Live for the WSL2 node (`scripts/ubuntu/provision.sh`), within the approved scope. |
| IP forwarding, NAT, Internet egress through the node | **Open: Stage 2 not approved.** Proposal success criterion "traffic flows through the selected node" is therefore only met for the tunnel subnet, not the Internet. Plan: `docs/STAGE2_REVIEW.md`. |
| nftables peer isolation | **Open** (firewall change needs approval). Issued configs are split-tunnel. |
| IPv6 leak policy and DNS | Full-tunnel configs route `::/0` into the tunnel and set DNS; the web issues split-tunnel configs until Stage 2. |
| Singapore, then Frankfurt and Virginia VPS | **Open.** No VPS exists; only the local WSL2 node is real and it is never labelled Singapore. The code and schema support more regions. |
| Caddy TLS reverse proxy, systemd service | Template (`deploy/`). |

## Verification still outstanding

- Run the upgraded app against the live database and node (needs PostgreSQL started
  from an elevated shell): migration to schema v2, admin sign-in, create/revoke.
- WSL shutdown/restart and node-reboot recovery rehearsal (needs maintenance approval).
- Changed-address endpoint repair (needs approval).
- Visual check on a phone (needs exposing the app beyond loopback, i.e. a TLS proxy).
