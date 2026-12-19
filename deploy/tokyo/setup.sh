#!/bin/bash
# One-time control-plane setup on the Tokyo node (run as root from this folder).
set -euo pipefail
cd "$(dirname "$0")"
echo '== swap (1 GB)'
if ! swapon --show | grep -q /swapfile; then
	fallocate -l 1G /swapfile; chmod 600 /swapfile; mkswap -q /swapfile; swapon /swapfile
	grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi
echo '== packages'
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq postgresql caddy > /dev/null
systemctl stop caddy   # configured later, once port 443 is open
echo '== user and files'
id sismulnet &>/dev/null || useradd --system --home-dir /var/lib/sismulnet --create-home --shell /usr/sbin/nologin sismulnet
# 755 root as provision-node.sh sets it: the node's wg-peerctl reads protected-peers here.
install -d -m 755 -o root -g root /etc/sismulnet
install -d -m 750 -o root -g sismulnet /etc/sismulnet/ssh
install -m 600 -o sismulnet -g sismulnet status_ed25519 manage_ed25519 /etc/sismulnet/ssh/
install -m 640 -o root -g sismulnet known_hosts /etc/sismulnet/ssh/
install -m 640 -o root -g sismulnet ssh_config /etc/sismulnet/ssh/config
install -m 755 sismulnet /usr/local/bin/sismulnet
install -d -m 700 /etc/wireguard
install -m 600 mgmt.key /etc/wireguard/sn-mgmt.key
install -m 600 sn-mgmt.conf /etc/wireguard/sn-mgmt.conf
echo '== loopback management address'
cat > /etc/systemd/system/sismulnet-loopback.service <<'UNIT'
[Unit]
Description=SismulNet: Tokyo's own management address (10.8.2.2) on lo
Before=sismulnet.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/sh -c 'ip addr replace 10.8.2.2/32 dev lo'
ExecStop=/bin/sh -c 'ip addr del 10.8.2.2/32 dev lo || true'

[Install]
WantedBy=multi-user.target
UNIT
echo '== PostgreSQL'
if [ ! -s /etc/sismulnet/db-password ]; then
	head -c 24 /dev/urandom | base64 | tr -d '/+=' > /etc/sismulnet/db-password
	chmod 600 /etc/sismulnet/db-password
fi
PW=$(cat /etc/sismulnet/db-password)
runuser -u postgres -- psql -q -v ON_ERROR_STOP=1 <<SQL
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'sismulnet_app') THEN CREATE ROLE sismulnet_app LOGIN; END IF;
END \$\$;
ALTER ROLE sismulnet_app PASSWORD '$PW';
SQL
runuser -u postgres -- psql -tAc "SELECT 1 FROM pg_database WHERE datname='sismulnet'" | grep -q 1 || runuser -u postgres -- createdb -O sismulnet_app sismulnet
sed "s|@DBURL@|postgres://sismulnet_app:$PW@127.0.0.1:5432/sismulnet?sslmode=disable|" application.json.in > /etc/sismulnet/application.json
chown root:sismulnet /etc/sismulnet/application.json; chmod 640 /etc/sismulnet/application.json
unset PW
echo '== services'
cat > /etc/systemd/system/sismulnet.service <<'UNIT'
[Unit]
Description=SismulNet control plane
After=network-online.target postgresql.service wg-quick@sn-mgmt.service sismulnet-loopback.service
Wants=network-online.target wg-quick@sn-mgmt.service sismulnet-loopback.service

[Service]
User=sismulnet
Group=sismulnet
ExecStart=/usr/local/bin/sismulnet -config /etc/sismulnet/application.json
Restart=always
RestartSec=3
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadOnlyPaths=/etc/sismulnet
MemoryMax=300M

[Install]
WantedBy=multi-user.target
UNIT
install -d -m 750 -o postgres -g postgres /var/backups/sismulnet
cp sismulnet-backup.service sismulnet-backup.timer /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now sismulnet-loopback.service sismulnet-backup.timer postgresql > /dev/null 2>&1
systemctl enable sismulnet.service wg-quick@sn-mgmt > /dev/null 2>&1
echo '== done (sn-mgmt and the app are enabled but not started)'
