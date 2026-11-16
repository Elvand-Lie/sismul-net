#!/usr/bin/env bash
set -euo pipefail
export WG_HIDE_KEYS=always
[[ $EUID == 0 ]] || { echo 'Run with sudo' >&2; exit 2; }
[[ $# == 1 ]] || { echo 'usage: sudo bash verify.sh CLIENT_PUBLIC_KEY' >&2; exit 2; }
systemctl is-active wg-quick@wg0
ip -4 addr show dev wg0
[[ $(sysctl -n net.ipv4.ip_forward) == 1 ]]
wg show wg0
stamp=$(wg show wg0 latest-handshakes | awk -v key="$1" '$1 == key {print $2}')
now=$(date +%s)
[[ -n $stamp && $stamp -gt 0 && $stamp -le $now && $((now-stamp)) -le 180 ]] || { echo 'FAIL: no recent handshake for requested peer' >&2; exit 1; }
echo 'PASS: recent handshake. Also run Windows tunnel and egress checks; handshake alone is insufficient.'
