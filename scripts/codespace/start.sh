#!/usr/bin/env bash
# Starts the SismulNet control plane inside a GitHub Codespace (demonstration use).
# It runs on every codespace start: rebuilds the management tunnel, starts
# PostgreSQL, writes the external configuration and (re)starts the app.
#
# Everything secret arrives as Codespaces secrets, never from the repository:
#   SISMULNET_NODES           JSON array of {"id","region","endpoint","public_key","subnet"}
#   SISMULNET_MGMT_WG_KEY     WireGuard private key of the management peer (.2 of every node)
#   SISMULNET_STATUS_SSH_KEY  base64 OpenSSH private key for the status accounts
#   SISMULNET_MANAGE_SSH_KEY  base64 OpenSSH private key for the manage accounts
#   SISMULNET_KNOWN_HOSTS     base64 known_hosts: each node's pinned host key on :2222/:2223
#   SISMULNET_ADMIN_EMAIL, SISMULNET_ADMIN_PASSWORD   first admin, created once
#
# Trust boundaries: the codespace only dials out (WireGuard to each node's public
# endpoint), so no inbound port is needed besides GitHub's HTTPS port forwarding of
# 127.0.0.1:8081. Node SSH listeners accept only the .2 address through the tunnel.
set -euo pipefail
cd "$(dirname "$0")/../.."

# `gh codespace ssh` shells lack the secrets and CODESPACE_NAME; load them from the
# files Codespaces keeps, so the script can also be rerun by hand.
shared=/workspaces/.codespaces/shared
for file in "$shared/user-secrets-envs.json" "$shared/environment-variables.json"; do
	[[ -r $file ]] || continue
	while IFS= read -r line; do
		name=${line%%=*}
		[[ -z ${!name:-} ]] && export "$line"
	done < <(jq -r 'to_entries[] | select(.key | test("^(SISMULNET_[A-Z_]+|CODESPACE_NAME)$")) | "\(.key)=\(.value)"' "$file")
done

missing=()
for name in SISMULNET_NODES SISMULNET_MGMT_WG_KEY SISMULNET_STATUS_SSH_KEY SISMULNET_MANAGE_SSH_KEY SISMULNET_KNOWN_HOSTS; do
	[[ -n ${!name:-} ]] || missing+=("$name")
done
if ((${#missing[@]})); then
	echo "SismulNet not started: missing Codespaces secrets: ${missing[*]} (see docs/CODESPACE.md)" >&2
	exit 0 # leave the codespace usable for development
fi

STATE=$HOME/.sismulnet
install -d -m 700 "$STATE" "$STATE/ssh"
umask 077

echo '== SSH identities and pinned host keys'
base64 -d <<< "$SISMULNET_STATUS_SSH_KEY" > "$STATE/ssh/status_ed25519"
base64 -d <<< "$SISMULNET_MANAGE_SSH_KEY" > "$STATE/ssh/manage_ed25519"
base64 -d <<< "$SISMULNET_KNOWN_HOSTS" > "$STATE/ssh/known_hosts"
{
	printf 'Host *-status *-manage\n    UserKnownHostsFile %s\n    IdentitiesOnly yes\n    StrictHostKeyChecking yes\n    BatchMode yes\n    ClearAllForwardings yes\n    PermitLocalCommand no\n\n' "$STATE/ssh/known_hosts"
	printf 'Host *-status\n    Port 2222\n    User sismul-status\n    IdentityFile %s\n\n' "$STATE/ssh/status_ed25519"
	printf 'Host *-manage\n    Port 2223\n    User sismul-manage\n    IdentityFile %s\n\n' "$STATE/ssh/manage_ed25519"
	jq -r '.[] | "Host \(.id)-status \(.id)-manage\n    HostName \(.subnet | sub("\\.0/24$"; ".1"))\n"' <<< "$SISMULNET_NODES"
} > "$STATE/ssh/config"

echo '== management tunnel (sn-mgmt)'
printf '%s\n' "$SISMULNET_MGMT_WG_KEY" | sudo tee /etc/wireguard/sn-mgmt.key > /dev/null
sudo chmod 600 /etc/wireguard/sn-mgmt.key
{
	printf '[Interface]\nAddress = %s\nPostUp = wg set %%i private-key /etc/wireguard/sn-mgmt.key\n' \
		"$(jq -r '[.[] | .subnet | sub("\\.0/24$"; ".2/32")] | join(", ")' <<< "$SISMULNET_NODES")"
	# Each node accepts only its own .2, but the kernel would pick the first address
	# for every route; pin the source per node.
	jq -r '.[] | .subnet | sub("\\.0/24$"; "") | "PostUp = ip route replace \(.).1/32 dev %i src \(.).2"' <<< "$SISMULNET_NODES"
	# Each node peer allows only its gateway (.1), so the control plane cannot reach clients.
	jq -r '.[] | "\n# \(.region)\n[Peer]\nPublicKey = \(.public_key)\nEndpoint = \(.endpoint)\nAllowedIPs = \(.subnet | sub("\\.0/24$"; ".1/32"))\nPersistentKeepalive = 25"' <<< "$SISMULNET_NODES"
} | sudo tee /etc/wireguard/sn-mgmt.conf > /dev/null
sudo chmod 600 /etc/wireguard/sn-mgmt.conf
sudo wg-quick down sn-mgmt 2> /dev/null || true
sudo wg-quick up sn-mgmt

echo '== PostgreSQL'
sudo service postgresql start
[[ -s $STATE/db-password ]] || head -c 24 /dev/urandom | base64 | tr -d '/+=' > "$STATE/db-password"
password=$(< "$STATE/db-password")
if ! sudo runuser -u postgres -- psql -tAc "SELECT 1 FROM pg_roles WHERE rolname='sismulnet_app'" | grep -q 1; then
	sudo runuser -u postgres -- psql -q -c "CREATE ROLE sismulnet_app LOGIN PASSWORD '$password'"
fi
if ! sudo runuser -u postgres -- psql -tAc "SELECT 1 FROM pg_database WHERE datname='sismulnet'" | grep -q 1; then
	sudo runuser -u postgres -- createdb --owner sismulnet_app sismulnet
fi

echo '== configuration'
host="${CODESPACE_NAME:?not in a codespace}-8081.${GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN:-app.github.dev}"
jq -n --arg db "postgres://sismulnet_app:$password@127.0.0.1:5432/sismulnet?sslmode=disable" \
	--arg host "$host" --arg ssh "$STATE/ssh/config" --argjson nodes "$SISMULNET_NODES" '{
	database_url: $db,
	listen: "127.0.0.1:8081",
	secure_cookies: true,
	allowed_hosts: [$host],
	activity_window_seconds: 180,
	reconcile_interval_seconds: 30,
	nodes: [$nodes[] | {
		id, region, endpoint, public_key, subnet,
		egress: true,
		status_target: "\(.id)-status", status_config: $ssh,
		management_target: "\(.id)-manage", management_config: $ssh
	}]
}' > "$STATE/application.json"

echo '== build and start'
go build -o "$STATE/sismulnet" .
pkill -f "$STATE/sismulnet -config" 2> /dev/null || true
nohup "$STATE/sismulnet" -config "$STATE/application.json" >> "$STATE/sismulnet.log" 2>&1 &
sleep 3
if ! pgrep -f "$STATE/sismulnet -config" > /dev/null; then
	tail -n 20 "$STATE/sismulnet.log" >&2
	exit 1
fi
echo "SismulNet is running: https://$host (log: $STATE/sismulnet.log)"
echo "Make the port public for phones: gh codespace ports visibility 8081:public -c $CODESPACE_NAME"
