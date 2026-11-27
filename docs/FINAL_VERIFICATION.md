# Final verification — 27 November 2026 (UTC+7)

All results below were observed, not assumed. Raw logs are in the ignored `tmp/final/`
directory. The real system: Windows 11 control plane (Go, PostgreSQL 17 service),
Ubuntu 24.04.4 WSL2 node `local-1` (kernel 6.6.87.2, Docker active), Windows
WireGuard tunnel `sismul-local` as the protected management peer `.2`.

## Approved infrastructure changes (owner approval, batch A–C)

| Change | Result |
|---|---|
| Live database backed up, then migrated v1 → v3 | Pre-migration dump kept; 3 devices, 13 audit events preserved; legacy operator became the admin |
| Admin initialised with a generated password | Stored only in `%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt` (user ACL) |
| `provision-node.sh` on the WSL node (EGRESS=yes) | 19/19 `verify-node.sh` checks; second run changed nothing; `wg0.conf` hash unchanged (`007fc28c…`); both sudo rules and Python helpers removed |
| Firewall | Only `SISMULNET-*` chains + jumps (also from `DOCKER-USER`); Docker's rule set unchanged; `ip_forward=1` persisted |
| `egress: true` for `local-1` in the external app config | Backup of the previous file kept beside it |

## Live end-to-end (`python scripts/live-e2e.py`) — 40/40

A throwaway user issued a **full-tunnel** device through the web form. Its one-time
config went straight into a root-only directory for an isolated client namespace on
the node host (`scripts/node/client-test.sh`):

```
PASS reconciler confirms peer on the real node
PASS config cannot be retrieved again          PASS other user cannot see the device
PASS ping VPN gateway                          PASS recent handshake on node for this key
PASS node status SSH (2222) closed to clients  PASS node manage SSH (2223) closed to clients
PASS peer isolation: management peer .2 unreachable
PASS private network behind node (172.19.64.1) unreachable
PASS DNS lookup through tunnel                 PASS HTTPS to the Internet through tunnel
PASS large HTTPS download (MTU/MSS)            PASS node NAT counter increased (0 -> 5 packets)
PASS IPv6 does not leave the namespace         Client transfer: rx=2165628 tx=156500
PASS dashboard shows recent activity / transfer counters
PASS revoke records revoking first             PASS reconciler confirms removal (revoked)
PASS revoked client can no longer reach the gateway / the Internet
PASS unmanaged peer reported as drift          PASS management peer shown as protected
PASS requested drift peer removed by reconciler PASS management peer refused and kept
PASS deactivated user is signed out / cannot sign in
PASS audit log contains user_created, login, pending, active, revoking, revoked,
     drift_removal_requested, drift_removed, drift_removal_refused, user_deactivated
```

After revocation the device kept its history (156 KB / 2.1 MB, last handshake) —
this verified the fix for a bug found during review (counters were reset to zero).

## Restart-recovery rehearsal (`python scripts/restart-rehearsal.py`) — 19/19

`wsl --terminate` (distribution restart while the kernel keeps the old `wg0`) and
`wsl --shutdown` (full VM restart). While the node was down a device was created
(stayed `pending` with "node observation unavailable") and one revoked (stayed
`revoking`); both completed after recovery. The boot hook restored managed peers
(`{"ok":true,"restored":2}` in the journal) before the reconciler ran. The control
plane restart kept all state and sessions. Two bugs found by earlier runs were fixed:
the stale-`wg0` start failure (now removed by the wg-quick drop-in) and a launcher
race before the Windows tunnel re-handshakes (now retried for up to 40 s).

## Automated tests

| Suite | Result |
|---|---|
| `go test ./... -count=1` against PostgreSQL 17 (`sismulnet_test`, throwaway schemas) | all pass: 15 control-plane tests, wg-peerctl, node, wireguard |
| `go test -race` on Linux (WSL Go 1.25.1, throwaway `postgres:17` container, host network) | all pass, no data races |
| `go vet ./...`, `go build ./...`, `GOOS=linux go build` (control plane and helper) | pass |
| Go helper on a real kernel WireGuard interface in an isolated namespace | add, idempotent add, address conflict, protected `.1/.2`, protected key, managed-peer drift refusal, drift removal, restore after peer loss, remove, tombstone; non-root capability path; unauthorised users refused |
| Firewall script in an isolated namespace with Docker-style chains | apply, idempotent rerun, legacy rules absorbed, `--remove` leaves nothing, EGRESS=no adds no NAT/forward; host rules unchanged |
| `caddy validate` (official image, no network), `systemd-analyze verify` | Caddyfile valid; all units valid |

Key test cases: authentication, hashed session tokens, logout, rate limiting, CSRF,
cross-origin and Host-header rejection, ownership (404 for other users), one-time
config and QR, HTMX polling/revoke, deactivation, drift removal via the reconciler
only, full vs split tunnel, v1→v2→v3 migration with data, two regions with
independent subnets and failure isolation, concurrent address allocation, worker
locks, retry and false-acknowledgement handling, counter history after revoke.

## Browser review (real Chromium preview)

Login, dashboard, add-device form, one-time config page with QR, device status
(HTMX polling pending→active, revoke with confirm dialog → revoking → revoked without
reload), Nodes & drift (topology, region cards, drift with protected badge, removal
history, audit), Users, About — at 1280 px and 390 px. Fixes from the review:
neutral styling for removed peers, "never seen" for new devices, live devices sorted
first, owner shown on the created page, phone-width tables without horizontal
scrolling, no `/static/` directory listing, marked supervisor placeholder.

## Backup and restore

The live database was dumped and restored into a new database on a separate
throwaway PostgreSQL cluster; counts matched exactly (schema 3, users 5, devices 9,
peers 9, audit events 71). A second restore into the same name was refused.

## Security review summary

Passwords bcrypt(12) with timing equalisation; session tokens stored as SHA-256;
cookies HttpOnly/SameSite=Lax (Secure behind TLS); per-session CSRF plus Go's
cross-origin protection; strict CSP (no inline script/style), `X-Frame-Options: DENY`,
`no-store`; Host allow-list. Every SQL statement is parameterised. Commands run as
fixed argument vectors (`ssh` to validated aliases with `StrictHostKeyChecking=yes`,
request JSON on stdin); the node helper validates again and enforces its own
protections. No private key, config, password or cookie is logged. Remaining
limitation: the prototype serves plain HTTP on loopback; TLS needs the VPS deployment.
