#!/usr/bin/env bash
# Requires separate approval; no WireGuard peers are changed by installation itself.
set -euo pipefail
[[ $EUID == 0 && ${1:-} == --apply && $# == 2 ]] || { echo 'After approval: sudo bash install-management.sh --apply /path/management-key.pub' >&2; exit 2; }
SOURCE=$(cd -- "$(dirname -- "$0")" && pwd)
mapfile -t KEY_LINES < "$2"
[[ ${#KEY_LINES[@]} == 1 ]] || { echo 'Expected one public key' >&2; exit 2; }
PUB=${KEY_LINES[0]%$'\r'}
[[ $PUB =~ ^ssh-ed25519\ [A-Za-z0-9+/=]+([[:space:]].*)?$ && $PUB != *$'\r'* ]] || { echo 'Expected an Ed25519 public key' >&2; exit 2; }
ssh-keygen -lf "$2" >/dev/null
systemctl is-active --quiet sismulnet-sshd.service
systemctl is-active --quiet wg-quick@wg0.service
if [[ ! -f /etc/sismulnet-management-account ]]; then
 if id sismul-manage &>/dev/null || [[ -e /etc/ssh/sshd_config_sismulnet_manager ]] || ss -H -lnt 'sport = :2223' | grep -q .; then
  echo 'Existing management account/configuration/listener requires review' >&2; exit 2
 fi
fi
AUTHORIZED="restrict,command=\"/usr/local/libexec/sismulnet-manage-ssh\" $PUB"
if [[ -e /home/sismul-manage/.ssh/authorized_keys ]] && [[ $(cat /home/sismul-manage/.ssh/authorized_keys) != "$AUTHORIZED" ]]; then
 echo 'Management key differs; refusing rotation' >&2; exit 2
fi
id sismul-manage &>/dev/null || useradd --user-group --create-home --shell /bin/sh sismul-manage
[[ $(getent passwd sismul-manage | cut -d: -f6) == /home/sismul-manage && $(id -nG sismul-manage) == sismul-manage ]] || { echo 'Unexpected account permissions' >&2; exit 2; }
passwd -l sismul-manage >/dev/null
touch /etc/sismulnet-management-account
chown root:root /home/sismul-manage
chmod 755 /home/sismul-manage
install -d -o root -g root -m 755 /home/sismul-manage/.ssh
printf '%s\n' "$AUTHORIZED" > /home/sismul-manage/.ssh/authorized_keys
chmod 644 /home/sismul-manage/.ssh/authorized_keys
chown root:root /home/sismul-manage/.ssh/authorized_keys
install -d -o root -g root -m 700 /var/lib/sismulnet
if [[ ! -e /var/lib/sismulnet/status-reader.before-management ]]; then
 install -o root -g root -m 600 /usr/local/libexec/wg-peerctl /var/lib/sismulnet/status-reader.before-management
fi
if [[ ! -e /var/lib/sismulnet/managed-peers.json ]]; then
 (umask 077; printf '{}\n' > /var/lib/sismulnet/managed-peers.json)
fi
install -o root -g root -m 755 "$SOURCE/wg-manage" /usr/local/libexec/sismulnet-manage
# The status identity/service stay unchanged; only add public AllowedIPs observations.
install -o root -g root -m 755 "$SOURCE/wg-peerctl" /usr/local/libexec/wg-peerctl
cat > /usr/local/libexec/sismulnet-manage-ssh <<'EOF'
#!/bin/sh
[ "$SSH_ORIGINAL_COMMAND" = manage ] || exit 2
exec /usr/bin/sudo -n /usr/local/libexec/sismulnet-manage
EOF
chmod 755 /usr/local/libexec/sismulnet-manage-ssh
RULE=$(mktemp)
trap 'rm -f -- "$RULE"' EXIT
printf 'sismul-manage ALL=(root) NOPASSWD: /usr/local/libexec/sismulnet-manage ""\n' > "$RULE"
visudo -cf "$RULE"
install -o root -g root -m 440 "$RULE" /etc/sudoers.d/sismulnet-manage
install -o root -g root -m 600 "$SOURCE/sshd_config_sismulnet_manager" /etc/ssh/sshd_config_sismulnet_manager
install -o root -g root -m 644 "$SOURCE/sismulnet-manager-sshd.service" /etc/systemd/system/sismulnet-manager-sshd.service
/usr/sbin/sshd -t -f /etc/ssh/sshd_config_sismulnet_manager
systemctl daemon-reload
systemctl enable --now sismulnet-manager-sshd.service
echo 'Management listener ready at 10.8.1.1:2223; no peers were added or removed.'
