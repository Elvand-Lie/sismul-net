#!/usr/bin/env bash
# Run only after explicit approval for live firewall and routing changes.
set -euo pipefail
[[ ${1:-} == --apply && ( $# == 1 || ( $# == 2 && $2 == --tunnel-only ) ) ]] || { echo 'After review and approval: sudo bash provision.sh --apply [--tunnel-only]' >&2; exit 2; }
TUNNEL_ONLY=false
[[ ${2:-} != --tunnel-only ]] || TUNNEL_ONLY=true
[[ $EUID == 0 ]] || { echo 'Run as root' >&2; exit 2; }
source /etc/os-release
[[ $ID == ubuntu ]] || { echo 'Ubuntu required' >&2; exit 2; }
# Do not fight another firewall manager. No reset, flush, policy change or SSH edit.
if command -v ufw >/dev/null && ufw status | grep -q '^Status: active'; then
 echo 'Active UFW detected. Stop: arrange reviewed UFW rules instead; do not disable it blindly.' >&2; exit 2
fi
if systemctl is-active --quiet firewalld; then echo 'Active firewalld: manual firewall integration required' >&2; exit 2; fi
if [[ -e /etc/wireguard/wg0.conf ]] && ! grep -qx '# SismulNet managed' /etc/wireguard/wg0.conf; then
 echo 'Existing unmanaged wg0.conf; refusing to overwrite' >&2; exit 2
fi
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends --no-upgrade wireguard-tools iptables python3 curl
WAN=$(ip -4 route show default | awk 'NR==1 {print $5}')
[[ $WAN =~ ^[a-zA-Z0-9_.:-]+$ ]] || { echo 'Cannot identify WAN interface' >&2; exit 2; }
# Native nftables rules may override these accepts. Refuse unknown rulesets.
if command -v nft >/dev/null && nft list tables | grep -Ev '^table (ip filter|ip nat|ip6 filter|ip6 nat)$' | grep -q .; then
 echo 'Custom nftables tables found; reviewed firewall integration required' >&2; exit 2
fi
umask 077
install -d -m 700 /etc/wireguard
exec 9>/run/lock/sismulnet.lock
flock -x 9
if [[ ! -e /etc/wireguard/wg0.conf ]]; then
 KEY=$(wg genkey)
 printf '# SismulNet managed\n[Interface]\nAddress = 10.8.1.1/24\nListenPort = 51820\nPrivateKey = %s\n' "$KEY" > /etc/wireguard/wg0.conf
 unset KEY
fi
chmod 600 /etc/wireguard/wg0.conf
if [[ $TUNNEL_ONLY == false ]]; then
 printf 'net.ipv4.ip_forward=1\n' > /etc/sysctl.d/90-sismulnet.conf
 sysctl -w net.ipv4.ip_forward=1
fi
install -d -m 755 /usr/local/libexec
cat > /usr/local/libexec/sismulnet-firewall <<EOF
#!/usr/bin/env bash
set -euo pipefail
# Additive rules scoped to this VPN; established SSH/default policies untouched.
iptables -w -C INPUT -p udp --dport 51820 -j ACCEPT 2>/dev/null || iptables -w -I INPUT 1 -p udp --dport 51820 -j ACCEPT
iptables -w -C INPUT -i wg0 -s 10.8.1.0/24 -p icmp -j ACCEPT 2>/dev/null || iptables -w -I INPUT 1 -i wg0 -s 10.8.1.0/24 -p icmp -j ACCEPT
EOF
# A first handshake and gateway ping need no FORWARD or NAT changes.
if [[ $TUNNEL_ONLY == false ]]; then
cat >> /usr/local/libexec/sismulnet-firewall <<EOF
iptables -w -C FORWARD -i wg0 -o $WAN -s 10.8.1.0/24 -j ACCEPT 2>/dev/null || iptables -w -I FORWARD 1 -i wg0 -o $WAN -s 10.8.1.0/24 -j ACCEPT
iptables -w -C FORWARD -i $WAN -o wg0 -d 10.8.1.0/24 -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || iptables -w -I FORWARD 1 -i $WAN -o wg0 -d 10.8.1.0/24 -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT
iptables -w -t nat -C POSTROUTING -s 10.8.1.0/24 -o $WAN -j MASQUERADE 2>/dev/null || iptables -w -t nat -A POSTROUTING -s 10.8.1.0/24 -o $WAN -j MASQUERADE
EOF
fi
chmod 755 /usr/local/libexec/sismulnet-firewall
cat > /etc/systemd/system/sismulnet-firewall.service <<'EOF'
[Unit]
Description=SismulNet additive WireGuard firewall rules
Wants=network-online.target
After=network-online.target
Before=wg-quick@wg0.service
[Service]
Type=oneshot
ExecStart=/usr/local/libexec/sismulnet-firewall
RemainAfterExit=yes
[Install]
WantedBy=multi-user.target
EOF
install -d /etc/systemd/system/wg-quick@wg0.service.d
cat > /etc/systemd/system/wg-quick@wg0.service.d/firewall.conf <<'EOF'
[Unit]
Requires=sismulnet-firewall.service
After=sismulnet-firewall.service
EOF
systemctl daemon-reload
systemctl enable sismulnet-firewall.service wg-quick@wg0.service
# Reapply checks even on rerun, in case another process removed rules.
/usr/local/libexec/sismulnet-firewall
systemctl start sismulnet-firewall.service wg-quick@wg0.service
printf 'Server PUBLIC key: '
wg show wg0 public-key
if [[ $TUNNEL_ONLY == true ]]; then
 printf 'Tunnel-only setup applied. No forwarding/NAT rules added; existing rules were not removed.\n'
fi
printf 'Provisioned. Handshake, traffic and reboot persistence still require verification.\n'
