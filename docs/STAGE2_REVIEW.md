# Stage 2 IPv4 egress — proposal only, not approved or applied

Keep the original Windows split tunnel, its default route, both SSH listeners and
Docker unchanged. Start with the isolated client in [the separate review](CLIENT_TEST_REVIEW.md),
after its handshake is verified. A separate client test and Stage 2 need separate approvals.
The [client prerequisite has now passed](CLIENT_TEST_VERIFICATION.md); Stage 2 itself
remains unapproved and unapplied.

## Minimum proposed changes

1. Read actual default-route interface, IPv4 forwarding, firewall managers, rules/order,
   interface MTUs and public server identity. Currently eth0 is the uplink, forwarding
   is already **1**, FORWARD policy is DROP, and Docker owns existing forwarding/NAT
   chains. Do not disable a firewall manager, flush rules or change policies.
2. Initially keep forwarding as found if it is 1. If it is 0, stop for review of
   enabling it. A later persistence file would contain only `net.ipv4.ip_forward=1`;
   it also needs review. Do not reset forwarding to 0 on rollback when Docker needs it.
3. Add three labelled, idempotent rules for **only the new test client's actual /32**:
   outbound wg0 → observed uplink; established/related return traffic; source NAT on
   that uplink. Insert scoped FORWARD accepts before Docker's existing hooks without
   modifying Docker chains. Preserve all other rules and policies. Proposed shapes:

   ```text
   filter FORWARD: -i wg0 -o UPLINK -s CLIENT/32 -m conntrack --ctstate NEW,ESTABLISHED,RELATED -m comment --comment sismulnet-stage2-out -j ACCEPT
   filter FORWARD: -i UPLINK -o wg0 -d CLIENT/32 -m conntrack --ctstate ESTABLISHED,RELATED -m comment --comment sismulnet-stage2-in -j ACCEPT
   nat POSTROUTING: -s CLIENT/32 -o UPLINK -m comment --comment sismulnet-stage2-nat -j MASQUERADE
   ```

   The /32 is the web-allocated test address, not the original `.2`. Final literal
   commands, insertion order and rollback must be reviewed with a fresh baseline.
   MASQUERADE uses the current egress-interface address; see the
   [iptables extension manual](https://man7.org/linux/man-pages/man8/iptables-extensions.8.html).
   The existing full `provision.sh --apply` is broader (/24, packages and persistence)
   than this proposal: **do not run it as a shortcut**.
4. On the isolated client only, extend AllowedIPs and namespace routes with one
   reviewed HTTPS destination IPv4 /32 and, later, a chosen public DNS resolver /32.
   Keep `10.8.1.0/24`. No `0.0.0.0/0`, Windows route, DNS setting or original-client
   configuration change is proposed. Its outer UDP socket keeps the existing host path.
5. First use `curl -4 --noproxy '*' --resolve DOMAIN:443:TARGET https://DOMAIN/...`
   for a fresh TLS request, avoiding DNS ambiguity and environment proxies. Then verify
   DNS explicitly with `dig -4 @RESOLVER DOMAIN`, with that resolver's /32 routed through
   WireGuard. The current generated client has no DNS override; no Linux-host/Windows
   resolver or DNS service will be changed. A future full-tunnel DNS policy is separate.

## Evidence required before claiming egress

- Record client `ip route get TARGET`, AllowedIPs, server key, handshake and counters.
  For the namespace design there is no physical interface/default bypass path inside
  that client. All test commands run with `ip netns exec sismul-client-test ...`.
- Snapshot the exact labelled FORWARD and POSTROUTING rule counters before/after a
  **new connection**. NAT counters typically count the first packet of each connection,
  not all payload bytes. Never reset or flush counters to simplify the demonstration.
- Capture only the test flow's packet headers on node wg0 and the actual uplink
  (`tcpdump -nn -i wg0 host CLIENT and host TARGET`, and uplink `host TARGET and port 443`).
  Require decrypted CLIENT traffic entering wg0 and matching source-translated traffic
  leaving eth0, plus replies and an authenticated HTTPS response. Review installation
  of tcpdump/dig if absent; do not silently add packages.
- A public-IP echo response can confirm the remote-observed address, but WSL and Windows
  share upstream NAT and can have the **same public IP without a VPN**. IP equality alone
  proves nothing about the tunnel path. Correlate the route, target, timing, tuple,
  packet captures and rule/counter deltas. SSH traffic also increases WireGuard counters.
- Negative control: stop only the isolated client's interface or remove only its
  test route after review; the request must fail without a direct fallback. Restore
  its test state and repeat. Never stop wg0 or the original Windows tunnel.
- Verify original ping/SSH, both dashboards, Windows default route and Docker rules
  afterward. Test MTU/large TLS payloads; small pings alone are insufficient. Restrict
  all claims to IPv4 selected traffic; IPv6/full-tunnel leak prevention is not implemented.

## Rollback

Keep a record of which exact commented rules were newly inserted. Delete only those
rules using their full specifications; preserve any matching rule that predated the test.
Delete only the test client's added namespace routes/AllowedIPs. Revoke that device
through the app and confirm actual removal. Remove a persistence file only if this
stage created it; preserve the pre-existing forwarding value and Docker requirements.
Do not restore a full iptables dump or whole WireGuard config over concurrent changes.
Re-run the demo checks. Firewall/routing changes and the egress proof remain unverified.
