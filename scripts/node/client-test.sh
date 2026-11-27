#!/usr/bin/env bash
# Isolated client test on the node host itself, used when no second machine exists.
# A WireGuard client lives in its own network namespace (it has only loopback and
# the tunnel, so it cannot bypass the VPN); its outer UDP socket stays in the host
# namespace, as described in https://www.wireguard.com/netns/.
#
#   sudo bash client-test.sh setup /run/sismulnet-client-test/client.conf
#   sudo bash client-test.sh check        # prints PASS/FAIL lines
#   sudo bash client-test.sh teardown     # removes namespace, interface and secrets
#
# The config is a one-time device configuration issued by the web UI. Keep it in a
# root-only directory; this script never prints it.
set -uo pipefail
NS=sismul-client-test
IF=sn-client
DIR=/run/sismulnet-client-test
[[ $EUID == 0 ]] || { echo 'Run as root' >&2; exit 2; }
in_ns() { ip netns exec "$NS" "$@"; }
field() { sed -n "s/^$1 *= *//p" "$DIR/client.conf" | head -1; }

setup() {
	local source=$1
	[[ ! -e /run/netns/$NS ]] || { echo 'namespace already exists; run teardown first' >&2; exit 2; }
	! ip link show "$IF" >/dev/null 2>&1 || { echo "$IF already exists" >&2; exit 2; }
	install -d -m 700 "$DIR"
	# Normalise line endings: configs saved on Windows use CRLF.
	(umask 077; tr -d '\r' < "$source" > "$DIR/client.conf.tmp")
	mv "$DIR/client.conf.tmp" "$DIR/client.conf"
	wg-quick strip "$DIR/client.conf" > "$DIR/wg.conf"
	chmod 600 "$DIR/wg.conf"
	ip netns add "$NS"
	ip link add "$IF" type wireguard
	ip link set "$IF" netns "$NS"
	ip -n "$NS" link set lo up
	in_ns wg setconf "$IF" "$DIR/wg.conf"
	ip -n "$NS" address add "$(field Address)" dev "$IF"
	ip -n "$NS" link set "$IF" mtu "$(field MTU)" up
	# Route exactly what the config's AllowedIPs says, as wg-quick would.
	for prefix in $(field AllowedIPs | tr ',' ' '); do
		case $prefix in
		0.0.0.0/0) ip -n "$NS" route add default dev "$IF" ;;
		::/0) ip -n "$NS" -6 route add default dev "$IF" 2>/dev/null || true ;;
		*) ip -n "$NS" route add "$prefix" dev "$IF" ;;
		esac
	done
	# `ip netns exec` uses /etc/netns/<name>/resolv.conf as the namespace's resolver.
	install -d -m 755 "/etc/netns/$NS"
	local dns
	dns=$(field DNS | tr ',' ' ')
	: > "/etc/netns/$NS/resolv.conf"
	for server in $dns; do echo "nameserver $server" >> "/etc/netns/$NS/resolv.conf"; done
	echo "Client namespace ready: $(field Address), routes: $(field AllowedIPs)"
}

result() { if [[ $2 == 0 ]]; then echo "PASS $1"; else echo "FAIL $1"; fi; }
expect_ok() { local label=$1; shift; "$@" >/dev/null 2>&1; result "$label" $?; }
expect_blocked() { local label=$1; shift; "$@" >/dev/null 2>&1; [[ $? != 0 ]]; result "$label" $?; }

check() {
	local subnet gateway key
	subnet=$(ip -n "$NS" -4 -o addr show dev "$IF" | awk '{print $4}')
	gateway=${subnet%.*}.1
	key=$(in_ns wg show "$IF" public-key 2>/dev/null || wg pubkey < <(field PrivateKey))
	expect_ok 'ping VPN gateway' in_ns ping -c 3 -W 2 "$gateway"
	local stamp now
	stamp=$(wg show wg0 latest-handshakes | awk -v k="$key" '$1 == k {print $2}')
	now=$(date +%s)
	[[ -n $stamp && $stamp -gt 0 && $((now - stamp)) -le 180 ]]
	result 'recent handshake on node for this key' $?
	expect_blocked 'node status SSH (2222) closed to clients' in_ns timeout 5 bash -c "exec 3<>/dev/tcp/$gateway/2222"
	expect_blocked 'node manage SSH (2223) closed to clients' in_ns timeout 5 bash -c "exec 3<>/dev/tcp/$gateway/2223"
	expect_blocked 'peer isolation: management peer .2 unreachable' in_ns ping -c 2 -W 2 "${subnet%.*}.2"
	if [[ $(field AllowedIPs) == *0.0.0.0/0* ]]; then
		local uplink_gateway
		uplink_gateway=$(ip -4 route show default | awk 'NR==1 {print $3}')
		expect_blocked "private network behind node ($uplink_gateway) unreachable" in_ns ping -c 2 -W 2 "$uplink_gateway"
		local before after
		before=$(iptables -t nat -L SISMULNET-NAT -v -x -n | awk '/MASQUERADE/ {print $1}')
		expect_ok 'DNS lookup through tunnel' in_ns getent ahostsv4 www.cloudflare.com
		expect_ok 'HTTPS to the Internet through tunnel' in_ns curl -4 -sS --max-time 15 -o /dev/null https://www.cloudflare.com/cdn-cgi/trace
		expect_ok 'large HTTPS download (MTU/MSS)' in_ns curl -4 -sS --max-time 30 -o /dev/null https://speed.cloudflare.com/__down?bytes=2000000
		after=$(iptables -t nat -L SISMULNET-NAT -v -x -n | awk '/MASQUERADE/ {print $1}')
		[[ ${after:-0} -gt ${before:-0} ]]
		result "node NAT counter increased ($before -> $after packets)" $?
		expect_blocked 'IPv6 does not leave the namespace' in_ns ping -6 -c 2 -W 2 2606:4700:4700::1111
	else
		expect_blocked 'split tunnel: no Internet route' in_ns curl -4 -sS --max-time 8 -o /dev/null https://www.cloudflare.com/cdn-cgi/trace
	fi
	echo "Client transfer: $(in_ns wg show "$IF" transfer | awk '{print "rx="$2" tx="$3}')"
}

teardown() {
	ip netns del "$NS" 2>/dev/null || true
	ip link del "$IF" 2>/dev/null || true
	rm -rf "/etc/netns/$NS"
	if [[ -d $DIR ]]; then
		shred -u "$DIR"/* 2>/dev/null || rm -f "$DIR"/*
		rmdir "$DIR"
	fi
	echo 'Client test removed.'
}

case ${1:-} in
setup) [[ $# == 2 ]] || exit 2; setup "$2" ;;
check) check ;;
teardown) teardown ;;
*) echo 'usage: client-test.sh setup CONFIG | check | teardown' >&2; exit 2 ;;
esac
