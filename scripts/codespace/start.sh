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
	# NUL-separated, so a multi-line value cannot be split into a bogus name.
	while IFS= read -r -d '' name && IFS= read -r -d '' value; do
		[[ -n ${!name:-} ]] || export "$name=$value"
	done < <(jq -j 'to_entries[] | select(.key | test("^(SISMULNET_[A-Z_]+|CODESPACE_NAME|GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN)$")) | "\(.key)\u0000\(.value)\u0000"' "$file")
done

missing=()
for name in SISMULNET_NODES SISMULNET_MGMT_WG_KEY SISMULNET_STATUS_SSH_KEY SISMULNET_MANAGE_SSH_KEY SISMULNET_KNOWN_HOSTS; do
	[[ -n ${!name:-} ]] || missing+=("$name")
done
if ((${#missing[@]})); then
	echo "SismulNet not started: missing Codespaces secrets: ${missing[*]} (see docs/CODESPACE.md)" >&2
	exit 0 # leave the codespace usable for development
fi

# Fail before touching anything if a node entry would produce a broken or injected
# wg-quick/ssh line (PostUp runs as root through a shell). \A and \z, because
# jq's $ also matches before a trailing newline.
jq -e 'type == "array" and length > 0 and all(.[];
	(.id | test("\\A[a-z0-9][a-z0-9-]*\\z")) and
	(.subnet | test("\\A10\\.8\\.(25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])\\.0/24\\z")) and
	(.public_key | test("\\A[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=\\z")) and
	(.endpoint | test("\\A[A-Za-z0-9.-]+:[0-9]{1,5}\\z")) and
	(.region | test("\\A[^\\n\\r]{1,40}\\z")) and
	((.latitude == null and .longitude == null) or
	 ((.latitude | type == "number" and . >= -90 and . <= 90) and
	  (.longitude | type == "number" and . >= -180 and . <= 180))))' <<< "$SISMULNET_NODES" > /dev/null ||
	{ echo 'SISMULNET_NODES is not a valid node list (see docs/CODESPACE.md)' >&2; exit 1; }

STATE=$HOME/.sismulnet
install -d -m 700 "$STATE" "$STATE/ssh"
umask 077

echo '== SSH identities and pinned host keys'
# Tolerates base64 wrapped at 76 columns or pasted with CRLF.
decode() { tr -d ' \t\r\n' <<< "$1" | base64 -d; }
decode "$SISMULNET_STATUS_SSH_KEY" > "$STATE/ssh/status_ed25519"
decode "$SISMULNET_MANAGE_SSH_KEY" > "$STATE/ssh/manage_ed25519"
decode "$SISMULNET_KNOWN_HOSTS" > "$STATE/ssh/known_hosts"
{
	printf 'Host *-status *-manage\n    UserKnownHostsFile %s\n    IdentitiesOnly yes\n    StrictHostKeyChecking yes\n    BatchMode yes\n    ClearAllForwardings yes\n    PermitLocalCommand no\n\n' "$STATE/ssh/known_hosts"
	printf 'Host *-status\n    Port 2222\n    User sismul-status\n    IdentityFile %s\n\n' "$STATE/ssh/status_ed25519"
	printf 'Host *-manage\n    Port 2223\n    User sismul-manage\n    IdentityFile %s\n\n' "$STATE/ssh/manage_ed25519"
	jq -r '.[] | "Host \(.id)-status \(.id)-manage\n    HostName \(.subnet | sub("\\.0/24$"; ".1"))\n"' <<< "$SISMULNET_NODES"
} > "$STATE/ssh/config"

echo '== management tunnel (sn-mgmt)'
sudo install -d -m 700 /etc/wireguard
printf '%s\n' "$SISMULNET_MGMT_WG_KEY" | sudo sh -c 'umask 077; cat > /etc/wireguard/sn-mgmt.key'
{
	printf '[Interface]\nAddress = %s\nPostUp = wg set %%i private-key /etc/wireguard/sn-mgmt.key\n' \
		"$(jq -r '[.[] | .subnet | sub("\\.0/24$"; ".2/32")] | join(", ")' <<< "$SISMULNET_NODES")"
	# Each node accepts only its own .2, but the kernel would pick the first address
	# for every route; pin the source per node.
	jq -r '.[] | .subnet | sub("\\.0/24$"; "") | "PostUp = ip route replace \(.).1/32 dev %i src \(.).2"' <<< "$SISMULNET_NODES"
	# Each node peer allows only its gateway (.1), so the control plane cannot reach clients.
	jq -r '.[] | "\n# \(.region)\n[Peer]\nPublicKey = \(.public_key)\nEndpoint = \(.endpoint)\nAllowedIPs = \(.subnet | sub("\\.0/24$"; ".1/32"))\nPersistentKeepalive = 25"' <<< "$SISMULNET_NODES"
} | sudo sh -c 'umask 077; cat > /etc/wireguard/sn-mgmt.conf'
# The app reads only the files written above; keep the keys out of its environment.
unset SISMULNET_MGMT_WG_KEY SISMULNET_STATUS_SSH_KEY SISMULNET_MANAGE_SSH_KEY SISMULNET_KNOWN_HOSTS
sudo wg-quick down sn-mgmt 2> /dev/null || true
sudo wg-quick up sn-mgmt

echo '== PostgreSQL'
sudo service postgresql start
[[ -s $STATE/db-password ]] || head -c 24 /dev/urandom | base64 | tr -d '/+=' > "$STATE/db-password"
# SQL goes over stdin so the password never appears in a process list. ALTER keeps
# the role in step with the file even if ~/.sismulnet was recreated.
sudo runuser -u postgres -- psql -q -v ON_ERROR_STOP=1 << SQL
DO \$\$ BEGIN
	IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'sismulnet_app') THEN
		CREATE ROLE sismulnet_app LOGIN;
	END IF;
END \$\$;
ALTER ROLE sismulnet_app WITH LOGIN PASSWORD '$(< "$STATE/db-password")';
SQL
if ! sudo runuser -u postgres -- psql -tAc "SELECT 1 FROM pg_database WHERE datname='sismulnet'" | grep -q 1; then
	sudo runuser -u postgres -- createdb --owner sismulnet_app sismulnet
fi

echo '== configuration'
host="${CODESPACE_NAME:?not in a codespace}-8081.${GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN:-app.github.dev}"
# GitHub's forwarder rewrites Host (and a same-origin Origin) to localhost:8081,
# which the app always accepts; the public name is listed for completeness.
# X-Forwarded-For is deliberately NOT trusted: the forwarder passes it exactly as
# the client sent it, and the login limiter is keyed by client IP, so trusting it
# would let anyone guess passwords without limit. Every visitor therefore shares
# the 127.0.0.1 buckets: guessing stays capped, at the cost that a stranger can
# lock logins for 15 minutes while the port is public (restart the app to clear).
jq -n --rawfile pw "$STATE/db-password" \
	--arg host "$host" --arg ssh "$STATE/ssh/config" --argjson nodes "$SISMULNET_NODES" '{
	database_url: ("postgres://sismulnet_app:" + ($pw | rtrimstr("\n") | @uri) + "@127.0.0.1:5432/sismulnet?sslmode=disable"),
	listen: "127.0.0.1:8081",
	secure_cookies: true,
	allowed_hosts: [$host],
	activity_window_seconds: 180,
	reconcile_interval_seconds: 30,
	nodes: [$nodes[] | {
		id, region, endpoint, public_key, subnet,
		egress: true,
		latitude, longitude,
		status_target: "\(.id)-status", status_config: $ssh,
		management_target: "\(.id)-manage", management_config: $ssh
	}]
}' > "$STATE/application.json"

echo '== build and start'
go build -o "$STATE/sismulnet" .
# Stop a previous instance and wait for its graceful shutdown (up to 5 s) to free
# the port, then start detached so it outlives postStartCommand and SSH shells.
# The PID file survives a codespace stop/start while PIDs restart, so check the
# process name (not /proc/PID/exe: go build has just replaced the binary).
old=$(cat "$STATE/sismulnet.pid" 2> /dev/null || true)
if [[ $old =~ ^[0-9]+$ && -r /proc/$old/comm && $(< "/proc/$old/comm") == sismulnet ]]; then
	kill "$old" 2> /dev/null || true
	for _ in $(seq 1 40); do kill -0 "$old" 2> /dev/null || break; sleep 0.2; done
	kill -9 "$old" 2> /dev/null || true
fi
setsid "$STATE/sismulnet" -config "$STATE/application.json" < /dev/null >> "$STATE/sismulnet.log" 2>&1 &
pid=$!
echo "$pid" > "$STATE/sismulnet.pid"
# Ready once /healthz answers; fail fast if the process dies (about 30 s at most).
ready=no
for _ in $(seq 1 30); do
	kill -0 "$pid" 2> /dev/null || break
	if curl -fsS --max-time 20 -o /dev/null http://127.0.0.1:8081/healthz 2> /dev/null; then ready=yes; break; fi
	sleep 1
done
if [[ $ready != yes ]]; then
	tail -n 20 "$STATE/sismulnet.log" >&2
	exit 1
fi
echo "SismulNet is running: https://$host (log: $STATE/sismulnet.log)"
echo "Make the port public for phones: gh codespace ports visibility 8081:public -c $CODESPACE_NAME"
