#!/usr/bin/env bash
# Read-only node check. Exits non-zero on the first failed expectation.
#   sudo bash verify-node.sh
set -uo pipefail
[[ $EUID == 0 ]] || { echo 'Run as root' >&2; exit 2; }
# shellcheck source=/dev/null
source /etc/sismulnet/node.env
failures=0
check() {
	local label=$1; shift
	if "$@" >/dev/null 2>&1; then echo "PASS $label"; else echo "FAIL $label"; failures=$((failures + 1)); fi
}
check 'wg-quick@wg0 active' systemctl is-active wg-quick@wg0
check 'firewall service active' systemctl is-active sismulnet-firewall
check 'status listener active' systemctl is-active sismulnet-sshd
check 'manage listener active' systemctl is-active sismulnet-manager-sshd
check "wg0 has ${NODE_SUBNET%.0/24}.1/24" sh -c "ip -4 -o addr show dev wg0 | grep -q 'inet ${NODE_SUBNET%.0/24}.1/24 '"
check 'helper has only cap_net_admin' sh -c "getcap /usr/local/libexec/sismulnet-peerctl | grep -q 'cap_net_admin=ep\$'"
check 'helper not world-executable' sh -c "[ \$(stat -c %a /usr/local/libexec/sismulnet-peerctl) = 750 ]"
check 'no SismulNet sudo rules' sh -c '! ls /etc/sudoers.d/sismulnet-* 2>/dev/null | grep -q .'
check 'protected peers listed' sh -c "grep -qv '^#' /etc/sismulnet/protected-peers"
check 'status works as sismul-status' sh -c "runuser -u sismul-status -- /usr/local/libexec/sismulnet-peerctl status | grep -q '\"interface_up\":true'"
check 'status account cannot manage' sh -c "! echo '{}' | runuser -u sismul-status -- /usr/local/libexec/sismulnet-peerctl manage"
check 'peer isolation rule' iptables -C SISMULNET-FORWARD -i wg0 -o wg0 -j DROP
check 'clients blocked from node services' iptables -C SISMULNET-INPUT -i wg0 -j DROP
check 'private destinations blocked' iptables -C SISMULNET-FORWARD -i wg0 -d 10.0.0.0/8 -j DROP
check 'IPv6 from clients dropped' ip6tables -C FORWARD -i wg0 -j DROP
check 'TCP MSS clamped' iptables -t mangle -C SISMULNET-MSS -p tcp --tcp-flags SYN,RST SYN -j TCPMSS --clamp-mss-to-pmtu
if [[ ${EGRESS:-no} == yes ]]; then
	check 'IPv4 forwarding on' sh -c '[ "$(sysctl -n net.ipv4.ip_forward)" = 1 ]'
	check 'forwarding persists' grep -qx 'net.ipv4.ip_forward=1' /etc/sysctl.d/90-sismulnet.conf
	check 'egress NAT rule' sh -c "iptables -t nat -S SISMULNET-NAT | grep -q 'MASQUERADE'"
fi
echo "Peers on wg0: $(wg show wg0 peers | wc -l)"
((failures == 0)) && echo 'Node OK' || { echo "$failures check(s) failed"; exit 1; }
