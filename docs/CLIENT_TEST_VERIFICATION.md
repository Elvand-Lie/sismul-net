# Isolated client: real handshake and revocation verified

Verified **17 November 2026 (UTC+7)**, with the owner's approval of
[the exact namespace plan](CLIENT_TEST_REVIEW.md). No application code or service
configuration was changed. Before execution, `sismul-client-test`, `sn-client` and
`/run/sismulnet-client-test` were confirmed unused. Commands matched the reviewed
sequence: create the new WireGuard interface in the host namespace, move it, then
apply only the isolated client's configuration, address, MTU and split route.

## Actual results

- The real :8081 web form registered **device 3**, address **10.8.1.3/32**.
  The one-time response was non-cacheable and showed `pending`; actual provisioning
  was confirmed before `active`. The new public key was
  `jRNSG3wvijv48UxiP6VnFdhXAAFzaHFABt3l5tEwylk=`.
- The private configuration passed through process memory into root-owned **0700**
  `/run/sismulnet-client-test/`; original/stripped secret files had mode **0600**.
  No client configuration was written to the repository or Windows disk. `wg-quick
  strip` produced the native configuration without executing hooks.
- The applied public key, server key, endpoint, address and AllowedIPs matched the
  issued configuration. The namespace contained only loopback and `sn-client`, with
  its sole IPv4 main-table route **10.8.1.0/24**. Client MTU was **1380**, as reviewed.
- Both client and server recorded a fresh handshake at **2026-11-16T22:02:34Z**
  (Unix **1794866554**). Isolated gateway ping: **3 sent, 3 received, 0% loss**,
  0.395–0.899 ms. During these pings, client RX/TX and server RX/TX each increased
  by **384 bytes**. Server peer count increased from one to two.
- The actual dashboard detail page and NodeDriver API reported **active recently**
  with the new key's fresh handshake. Subsequent detail requests did not expose the
  private configuration again.
- Web revoke showed `revoking`, then `revoked` after actual server peer removal.
  With `sn-client` still **UP**, using its unchanged address and route, the next
  **3 pings received 0 replies (100% loss)**. Client RX increased by **0 bytes**.
  The negative control ran before disabling or deleting the test interface.
- PostgreSQL retained `pending → active → revoking → revoked` for device 3.
  The record is a revoked tombstone; there are no private/configuration columns.

## Cleanup and preservation

The test interface's public key and namespace identity were checked before deletion;
no process remained in the namespace. Only `sn-client`, `sismul-client-test` and the
three known test files/directory under `/run/sismulnet-client-test` were removed.
The namespace, host interface name and secret directory were independently confirmed
absent afterward. Public ownership/audit tombstones remain intentionally.

`Start-Demo.ps1 -CheckOnly` passed after cleanup: the original Windows tunnel had
3/3 gateway replies, a recent handshake and increasing real counters; both dashboards
were operational with **one peer**. Their process IDs remained **1956 (:8080)** and
**26956 (:8081)**. PostgreSQL, both restricted SSH services and Docker stayed running.
All 11 live SSH restriction checks passed again.

The full persistent server WireGuard configuration checksum/public state, original
Windows tunnel/status files, Linux firewall/NAT/Docker/SSH state, Windows firewall
rules/routes and earlier verification reports matched their saved baselines. No
host-route, firewall, forwarding, NAT, Windows routing or WSL-mode change was applied.
Secret-free local evidence is under ignored `tmp/isolated-client/`.

This verifies a newly issued **Linux** client configuration and revocation over the
same-kernel/local UDP path. It does not verify a new Windows client, external/LAN
reachability, large-packet/TCP usability, WSL restart recovery or Internet egress.
[Stage 2](STAGE2_REVIEW.md) remains unapplied and requires separate approval.
