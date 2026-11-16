#!/usr/bin/env bash
set -euo pipefail
[[ $EUID == 0 && ${1:-} == --apply && $# == 2 ]] || { echo 'After approval: sudo bash install-status.sh --apply /path/status-key.pub' >&2; exit 2; }
mapfile -t KEY_LINES < "$2"
[[ ${#KEY_LINES[@]} == 1 ]] || { echo 'Expected exactly one public key line' >&2; exit 2; }
PUB=${KEY_LINES[0]%$'\r'}
[[ $PUB =~ ^ssh-ed25519\ [A-Za-z0-9+/=]+([[:space:]].*)?$ ]] || { echo 'Expected an Ed25519 PUBLIC key' >&2; exit 2; }
[[ $PUB != *$'\r'* ]] || { echo 'Invalid public key line' >&2; exit 2; }
ssh-keygen -lf "$2" >/dev/null
AUTHORIZED="restrict,command=\"/usr/local/libexec/sismulnet-ssh\" $PUB"
if [[ -e /home/sismul-status/.ssh/authorized_keys ]] && [[ $(cat /home/sismul-status/.ssh/authorized_keys) != "$AUTHORIZED" ]]; then
 echo 'Existing status key differs; key rotation requires separate review' >&2; exit 2
fi
# Always review existing account if present, rather than modifying an unknown user.
if id sismul-status &>/dev/null && [[ ! -f /etc/sismulnet-status-account ]]; then echo 'Existing account requires manual review' >&2; exit 2; fi
id sismul-status &>/dev/null || useradd --user-group --create-home --shell /bin/sh sismul-status
[[ $(getent passwd sismul-status | cut -d: -f6) == /home/sismul-status ]] || { echo 'Unexpected account home' >&2; exit 2; }
[[ $(id -nG sismul-status) == sismul-status ]] || { echo 'Unexpected account groups; review permissions first' >&2; exit 2; }
touch /etc/sismulnet-status-account
passwd -l sismul-status >/dev/null
install -d -m 755 /usr/local/libexec
install -o root -g root -m 755 "$(dirname "$0")/wg-peerctl" /usr/local/libexec/wg-peerctl
cat > /usr/local/libexec/sismulnet-status <<'EOF'
#!/bin/sh
[ "$#" -eq 0 ] || exit 2
exec /usr/local/libexec/wg-peerctl status
EOF
cat > /usr/local/libexec/sismulnet-ssh <<'EOF'
#!/bin/sh
[ "$SSH_ORIGINAL_COMMAND" = status ] || exit 2
exec /usr/bin/sudo -n /usr/local/libexec/sismulnet-status
EOF
chmod 755 /usr/local/libexec/sismulnet-{status,ssh}
SUDOERS=$(mktemp)
trap 'rm -f -- "$SUDOERS"' EXIT
printf 'sismul-status ALL=(root) NOPASSWD: /usr/local/libexec/sismulnet-status ""\n' > "$SUDOERS"
visudo -cf "$SUDOERS"
install -o root -g root -m 440 "$SUDOERS" /etc/sudoers.d/sismulnet-status
# Root owns the home and authorized_keys, so this account cannot remove restrictions.
chown root:root /home/sismul-status
chmod 755 /home/sismul-status
install -d -o root -g root -m 755 /home/sismul-status/.ssh
printf '%s\n' "$AUTHORIZED" > /home/sismul-status/.ssh/authorized_keys
chown root:root /home/sismul-status/.ssh/authorized_keys
chmod 644 /home/sismul-status/.ssh/authorized_keys
printf 'Installed status-only SSH account. Test both status and rejection of other commands.\n'
