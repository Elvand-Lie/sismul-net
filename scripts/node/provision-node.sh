#!/usr/bin/env bash
# Provisions or upgrades one SismulNet WireGuard node (Ubuntu 22.04/24.04).
#
#   sudo bash provision-node.sh --apply node.env
#
# node.env (no secrets) must set:
#   NODE_SUBNET=10.8.1.0/24            this region's tunnel /24 (.1 gateway, .2 management)
#   MANAGEMENT_PEER_KEY=<base64>        WireGuard public key of the control plane's
#                                       management interface; it becomes the protected
#                                       .2 peer and the only source allowed to SSH in
#   EGRESS=yes|no                       forward and NAT client traffic to the Internet
# optional:
#   WAN_IF=eth0                         uplink (default: interface of the default route)
#   STATUS_KEY_FILE=/path/status.pub    control plane SSH keys (Ed25519); required on a
#   MANAGE_KEY_FILE=/path/manage.pub    new node, optional when accounts already exist
#
# The script is idempotent: rerunning it with the same file changes nothing. It
# refuses instead of overwriting anything it did not create (an unmanaged wg0.conf,
# a different management peer, rotated SSH keys, an active UFW/firewalld). It never
# touches the administrator's own ssh.service, default firewall policies or Docker.
# The node's WireGuard private key is generated here and never leaves the node.
set -euo pipefail
[[ $EUID == 0 && ${1:-} == --apply && $# == 2 && -f $2 ]] || { echo 'usage: sudo bash provision-node.sh --apply node.env' >&2; exit 2; }
SOURCE=$(cd -- "$(dirname -- "$0")" && pwd)
ENV_SOURCE=$(realpath "$2")
# shellcheck source=/dev/null
source "$ENV_SOURCE"
. /etc/os-release
[[ $ID == ubuntu ]] || { echo 'Ubuntu required' >&2; exit 2; }

fail() { echo "provision-node: $*" >&2; exit 2; }
valid_key() { [[ $1 =~ ^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=$ ]]; }

[[ ${NODE_SUBNET:-} =~ ^10\.8\.([0-9]{1,3})\.0/24$ && ${BASH_REMATCH[1]} -le 255 ]] || fail 'NODE_SUBNET must be 10.8.x.0/24'
valid_key "${MANAGEMENT_PEER_KEY:-}" || fail 'MANAGEMENT_PEER_KEY must be a WireGuard public key'
[[ ${EGRESS:-} == yes || ${EGRESS:-} == no ]] || fail 'EGRESS must be yes or no'
PREFIX=${NODE_SUBNET%.0/24}
GATEWAY=$PREFIX.1
MANAGEMENT=$PREFIX.2
[[ -x $SOURCE/sismulnet-peerctl ]] || fail "build the helper first: GOOS=linux GOARCH=amd64 go build -o scripts/node/sismulnet-peerctl ./cmd/wg-peerctl"

# Do not fight another firewall manager.
if command -v ufw >/dev/null && ufw status | grep -q '^Status: active'; then fail 'UFW is active; integrate the rules with UFW instead'; fi
if systemctl is-active --quiet firewalld; then fail 'firewalld is active; manual integration required'; fi
CONF=/etc/wireguard/wg0.conf
if [[ -e $CONF ]] && ! grep -qx '# SismulNet managed' "$CONF"; then fail 'existing unmanaged wg0.conf; refusing to overwrite'; fi

echo '== packages'
export DEBIAN_FRONTEND=noninteractive
missing=()
for pkg in wireguard-tools iptables openssh-server libcap2-bin; do dpkg -s "$pkg" >/dev/null 2>&1 || missing+=("$pkg"); done
if ((${#missing[@]})); then
	apt-get update
	apt-get install -y --no-install-recommends --no-upgrade "${missing[@]}"
fi

exec 9>/run/lock/sismulnet-provision.lock
flock -x 9

echo '== WireGuard interface'
umask 077
install -d -m 700 /etc/wireguard
if [[ ! -e $CONF ]]; then
	key=$(wg genkey)
	printf '# SismulNet managed\n[Interface]\nAddress = %s/24\nListenPort = 51820\nPrivateKey = %s\n' "$GATEWAY" "$key" > "$CONF"
	unset key
fi
chmod 600 "$CONF"
grep -qx "Address = $GATEWAY/24" "$CONF" || fail "wg0.conf Address differs from $GATEWAY/24"
# The control plane's management peer is a static, protected peer at .2.
if ! grep -qx "PublicKey = $MANAGEMENT_PEER_KEY" "$CONF"; then
	grep -qx "AllowedIPs = $MANAGEMENT/32" "$CONF" && fail "another peer already uses $MANAGEMENT"
	printf '\n[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\n' "$MANAGEMENT_PEER_KEY" "$MANAGEMENT" >> "$CONF"
fi

echo '== node settings'
install -d -o root -g root -m 755 /etc/sismulnet
{
	echo "# Written by provision-node.sh; read by sismulnet-firewall."
	echo "NODE_SUBNET=$NODE_SUBNET"
	echo "EGRESS=$EGRESS"
	[[ -n ${WAN_IF:-} ]] && echo "WAN_IF=$WAN_IF"
	echo "WIREGUARD_PORT=51820"
} > /etc/sismulnet/node.env.new
chmod 644 /etc/sismulnet/node.env.new
mv /etc/sismulnet/node.env.new /etc/sismulnet/node.env
# Every static peer in wg0.conf (at least the management peer) is protected from
# the helper, so neither a bug nor a compromised control plane can remove it.
{ echo '# Static peers from wg0.conf; wg-peerctl never changes these.'; sed -n 's/^PublicKey = //p' "$CONF"; } > /etc/sismulnet/protected-peers
chmod 644 /etc/sismulnet/protected-peers

echo '== accounts'
getent group sismulnet-wg >/dev/null || groupadd --system sismulnet-wg
# install_account USER KEYFILE FORCED_COMMAND
install_account() {
	local user=$1 keyfile=$2 command=$3 home=/home/$1
	if ! id "$user" >/dev/null 2>&1; then
		[[ -n $keyfile ]] || fail "$user does not exist; set its *_KEY_FILE"
		useradd --user-group --create-home --shell /bin/sh "$user"
	fi
	passwd -l "$user" >/dev/null
	usermod -a -G sismulnet-wg "$user"
	chown root:root "$home"
	chmod 755 "$home"
	install -d -o root -g root -m 755 "$home/.ssh"
	if [[ -n $keyfile ]]; then
		local pub
		pub=$(tr -d '\r' < "$keyfile")
		[[ $pub =~ ^ssh-ed25519\ [A-Za-z0-9+/=]+([[:space:]].*)?$ && $(wc -l <<< "$pub") == 1 ]] || fail "$keyfile must hold one Ed25519 public key"
		local line="restrict,command=\"$command\" $pub"
		if [[ -e $home/.ssh/authorized_keys && $(cat "$home/.ssh/authorized_keys") != "$line" ]]; then
			fail "$user already has a different key; rotate it deliberately"
		fi
		printf '%s\n' "$line" > "$home/.ssh/authorized_keys"
	fi
	[[ -s $home/.ssh/authorized_keys ]] || fail "$user has no authorized key"
	chown root:root "$home/.ssh/authorized_keys"
	chmod 644 "$home/.ssh/authorized_keys"
}
install_account sismul-status "${STATUS_KEY_FILE:-}" /usr/local/libexec/sismulnet-ssh
install_account sismul-manage "${MANAGE_KEY_FILE:-}" /usr/local/libexec/sismulnet-manage-ssh

echo '== peer helper (wgctrl, CAP_NET_ADMIN, no sudo)'
# Fresh cloud images do not ship /usr/local/libexec (the WSL prototype had it).
install -d -o root -g root -m 755 /usr/local/libexec
install -o root -g sismulnet-wg -m 750 "$SOURCE/sismulnet-peerctl" /usr/local/libexec/sismulnet-peerctl
setcap cap_net_admin+ep /usr/local/libexec/sismulnet-peerctl
install -d -o sismul-manage -g sismul-manage -m 700 /var/lib/sismulnet-peers
install -o sismul-manage -g sismul-manage -m 600 /dev/null /var/lib/sismulnet-peers/lock.new
[[ -e /var/lib/sismulnet-peers/lock ]] || mv /var/lib/sismulnet-peers/lock.new /var/lib/sismulnet-peers/lock
rm -f /var/lib/sismulnet-peers/lock.new
# Upgrade from the first prototype's Python helper: keep its ownership records as
# tombstones. Peers it wrote into wg0.conf would need a reviewed manual move.
OLD_MANIFEST=/var/lib/sismulnet/managed-peers.json
if [[ -e $OLD_MANIFEST && ! -e /var/lib/sismulnet-peers/peers.json ]]; then
	while read -r key; do
		grep -qx "PublicKey = $key" "$CONF" && fail "managed peer $key is still in wg0.conf; move it manually"
	done < <(python3 -c 'import json,sys; [print(k) for k in json.load(open(sys.argv[1]))]' "$OLD_MANIFEST")
	python3 -c 'import json,sys; old=json.load(open(sys.argv[1])); print(json.dumps({"peers": {k: {"address": v, "present": False} for k, v in old.items()}}, indent=2))' "$OLD_MANIFEST" > /var/lib/sismulnet-peers/peers.json
	chown sismul-manage:sismul-manage /var/lib/sismulnet-peers/peers.json
	chmod 600 /var/lib/sismulnet-peers/peers.json
fi
# Forced commands: each SSH key can run exactly one helper operation.
printf '#!/bin/sh\n[ "$SSH_ORIGINAL_COMMAND" = status ] || exit 2\nexec /usr/local/libexec/sismulnet-peerctl status\n' > /usr/local/libexec/sismulnet-ssh
printf '#!/bin/sh\n[ "$SSH_ORIGINAL_COMMAND" = manage ] || exit 2\nexec /usr/local/libexec/sismulnet-peerctl manage\n' > /usr/local/libexec/sismulnet-manage-ssh
chmod 755 /usr/local/libexec/sismulnet-ssh /usr/local/libexec/sismulnet-manage-ssh
# The Python helpers and their sudo rules are replaced by the capability binary.
rm -f /etc/sudoers.d/sismulnet-status /etc/sudoers.d/sismulnet-manage
rm -f /usr/local/libexec/sismulnet-status /usr/local/libexec/sismulnet-manage /usr/local/libexec/wg-peerctl

echo '== firewall'
install -o root -g root -m 755 "$SOURCE/sismulnet-firewall" /usr/local/libexec/sismulnet-firewall
install -o root -g root -m 644 "$SOURCE/sismulnet-firewall.service" /etc/systemd/system/sismulnet-firewall.service
if [[ $EGRESS == yes ]]; then
	printf '# Written by provision-node.sh: SismulNet clients use this node as their Internet gateway.\nnet.ipv4.ip_forward=1\n' > /etc/sysctl.d/90-sismulnet.conf
fi

echo '== services'
install -d /etc/systemd/system/wg-quick@wg0.service.d
install -o root -g root -m 644 "$SOURCE/wg-quick-sismulnet.conf" /etc/systemd/system/wg-quick@wg0.service.d/sismulnet.conf
rm -f /etc/systemd/system/wg-quick@wg0.service.d/firewall.conf
render() { sed -e "s/@GATEWAY@/$GATEWAY/" -e "s/@MANAGEMENT@/$MANAGEMENT/" "$1"; }
install -d -o root -g root -m 755 /run/sshd   # sshd -t needs it to validate configs
changed_listeners=()
for pair in "status:sshd_config_sismulnet:sismulnet-sshd" "manage:sshd_config_sismulnet_manager:sismulnet-manager-sshd"; do
	IFS=: read -r name config unit <<< "$pair"
	render "$SOURCE/sshd_config_$name.template" > "/etc/ssh/$config.new"
	chmod 600 "/etc/ssh/$config.new"
	/usr/sbin/sshd -t -f "/etc/ssh/$config.new" || fail "invalid $config"
	if ! cmp -s "/etc/ssh/$config.new" "/etc/ssh/$config" || ! cmp -s "$SOURCE/$unit.service" "/etc/systemd/system/$unit.service"; then
		mv "/etc/ssh/$config.new" "/etc/ssh/$config"
		install -o root -g root -m 644 "$SOURCE/$unit.service" "/etc/systemd/system/$unit.service"
		changed_listeners+=("$unit")
	else
		rm -f "/etc/ssh/$config.new"
	fi
done
systemctl daemon-reload
systemctl enable sismulnet-firewall.service wg-quick@wg0.service sismulnet-sshd.service sismulnet-manager-sshd.service
/usr/local/libexec/sismulnet-firewall
if ! systemctl is-active --quiet wg-quick@wg0.service; then
	# The drop-in removes a stale wg0 left from an earlier boot of a WSL instance.
	systemctl start wg-quick@wg0.service
else
	# Peers added by an older helper live only in the kernel; restore our owned ones.
	runuser -u sismul-manage -- /usr/local/libexec/sismulnet-peerctl restore >/dev/null
fi
for unit in "${changed_listeners[@]}"; do systemctl restart "$unit"; done
systemctl start sismulnet-sshd.service sismulnet-manager-sshd.service

echo '== result'
printf 'Node WireGuard public key: %s\n' "$(wg show wg0 public-key)"
printf 'SSH host key (pin this on the control plane): %s\n' "$(ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub)"
printf 'Listeners: %s:2222 (status) and %s:2223 (manage), reachable only from %s through the tunnel.\n' "$GATEWAY" "$GATEWAY" "$MANAGEMENT"
echo 'Provisioned. Verify with: sudo bash verify-node.sh'
