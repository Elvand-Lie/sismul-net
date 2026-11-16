# Separate-client handshake test — approved and verified

The owner approved this exact scope. The test passed and all temporary resources
were removed; see [actual results](CLIENT_TEST_VERIFICATION.md). The sequence below
records the reviewed procedure, not a request to rerun it automatically.

The original Windows tunnel must remain active: it carries both SSH identities.
There is no second machine/VM currently available, and WSL's NAT address is not
automatically reachable from another LAN device. No Windows firewall, LAN forwarding
or WSL mode change is proposed. This is a Linux client usability test, not proof that
a second Windows device or external network can reach the node.

Proposed environment: a temporary Linux network namespace named `sismul-client-test`,
containing only loopback and a new WireGuard client interface `sn-client`. Create that
interface in the original namespace, then move it: WireGuard keeps its outer UDP socket
in its birth namespace, so the original host's existing network reaches the server.
This uses the [official WireGuard namespace mechanism](https://www.wireguard.com/netns/).
Do not move eth0, wg0 or any Docker interface. No veth, new host address, host route,
forwarding/NAT, SSH or firewall rule is needed for gateway ping.

**Approved scope:** create/delete the named namespace and new interface; configure
only that client's keys/address and its namespace-local split route. These Linux
networking operations were performed only for this test and cleaned up. Recheck names are unused first.
Use one web-created device and the exact allocated address; never `.1` or `.2`.

After approval, save its one-time config outside the repository in an owner-only
directory. Transfer it without printing it into a root-only `/run/sismulnet-client-test/`
directory in WSL, mode 0600. Use `wg-quick strip` into a second root-only file there;
`wg setconf` cannot consume wg-quick fields such as Address/MTU. Do not log either file.

The concrete command sequence to review (Ubuntu root; substitute the actual new address):

```bash
ip netns list                         # name must be unused
ip link show                         # sn-client must be unused
ip netns add sismul-client-test
ip link add sn-client type wireguard
ip link set sn-client netns sismul-client-test
ip -n sismul-client-test link set lo up
ip netns exec sismul-client-test wg setconf sn-client /run/sismulnet-client-test/wg-only.conf
ip -n sismul-client-test address add CLIENT_ADDRESS/32 dev sn-client
ip -n sismul-client-test link set sn-client mtu 1380 up
ip -n sismul-client-test route add 10.8.1.0/24 dev sn-client
ip netns exec sismul-client-test ping -c 3 10.8.1.1
ip netns exec sismul-client-test wg show sn-client latest-handshakes
ip netns exec sismul-client-test wg show sn-client transfer
wg show wg0 latest-handshakes
wg show wg0 transfer
```

Require nonzero/recent matching handshake for the **new key on both interfaces**,
3/3 gateway replies and RX/TX growth on both peers. Compare with dashboard activity.
Read back the applied public peer settings and split route to confirm the generated
configuration was used. Then revoke through the web UI while the namespace still exists;
confirm peer absence, failed new-client ping and preserved original Windows ping/SSH.
Remove only `sn-client` in this namespace, delete this namespace, and remove its exact
ephemeral secret files/directory. Never flush wg0 or restore a whole server snapshot.

The current eth0 MTU is 1280; small gateway pings do not establish large-packet usability.
Observe MTUs and test larger payloads/TCP separately before claiming general usability.
Any client MTU adjustment must be reviewed; do not change the original demo configuration.
This namespace test shares the node kernel and local UDP path; external reachability
and a newly generated Windows client's import/handshake remain separate tests.
