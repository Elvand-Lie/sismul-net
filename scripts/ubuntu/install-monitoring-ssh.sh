#!/usr/bin/env bash
# Apply only after reviewing the exact listener, account and sudo permissions.
set -euo pipefail
[[ $EUID == 0 && ${1:-} == --apply && $# == 2 ]] || { echo 'After approval: sudo bash install-monitoring-ssh.sh --apply /path/status-key.pub' >&2; exit 2; }
SOURCE=$(cd -- "$(dirname -- "$0")" && pwd)
[[ -f $2 ]] || { echo 'Public key file not found' >&2; exit 2; }
ssh-keygen -lf "$2" >/dev/null
systemctl is-active --quiet wg-quick@wg0.service
ip -4 -o address show dev wg0 | grep -q 'inet 10.8.1.1/24 '

# Do not take over an existing administrative SSH installation.
if [[ ! -f /etc/sismulnet-sshd-managed ]]; then
 if command -v sshd >/dev/null || [[ -e /etc/ssh/sshd_config_sismulnet ]] || [[ -e /etc/systemd/system/sismulnet-sshd.service ]]; then
  echo 'Existing SSH installation/configuration requires manual review' >&2; exit 2
 fi
fi
if systemctl is-active --quiet ssh.service || systemctl is-active --quiet ssh.socket; then
 echo 'An existing SSH listener is active; refusing to replace or stop it' >&2; exit 2
fi

touch /etc/sismulnet-sshd-managed
# Ubuntu can auto-start SSH while installing it. Keep the general listeners masked.
systemctl mask ssh.service ssh.socket
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends --no-upgrade openssh-server
bash "$SOURCE/install-status.sh" --apply "$2"
install -o root -g root -m 600 "$SOURCE/sshd_config_sismulnet" /etc/ssh/sshd_config_sismulnet
install -o root -g root -m 644 "$SOURCE/sismulnet-sshd.service" /etc/systemd/system/sismulnet-sshd.service
install -d -o root -g root -m 755 /run/sshd
/usr/sbin/sshd -t -f /etc/ssh/sshd_config_sismulnet
systemctl daemon-reload
systemctl enable --now sismulnet-sshd.service
ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
echo 'Status SSH installed on 10.8.1.1:2222. Test status and denial cases from Windows.'
