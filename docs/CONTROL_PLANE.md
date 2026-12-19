# Control plane on the Tokyo node

Since 19 December 2026 the control plane runs 24/7 on the Tokyo VM (`sn-tokyo`,
Azure free size B2pts_v2, 2 ARM cores, about 950 MB RAM plus 1 GB swap), next to
Tokyo's own WireGuard node. Users reach it at **https://sismul-net.vercel.app/**.

```
browser ──HTTPS──> Vercel (sismul-net.vercel.app, rewrite only, no code)
                     └─HTTPS──> Caddy on Tokyo :443 (130-33-99-47.sslip.io, Let's Encrypt)
                                  └─> sismulnet app 127.0.0.1:8081 ── PostgreSQL (local)
                                        ├─ tyo-1: SSH to 10.8.2.1 from 10.8.2.2 on lo (same machine)
                                        └─ akl-1, sel-1: SSH through the sn-mgmt WireGuard tunnel
```

## Pieces

| Piece | Where |
|---|---|
| App binary | `/usr/local/bin/sismulnet` (linux/arm64), unit `sismulnet.service` (`MemoryMax=300M`, restarts on exit) |
| Config | `/etc/sismulnet/application.json` (640, group `sismulnet`); `allowed_hosts` lists `130-33-99-47.sslip.io` and `sismul-net.vercel.app` |
| Database | PostgreSQL 16 on 127.0.0.1, database `sismulnet`; password in `/etc/sismulnet/db-password` (600 root) |
| Backups | `sismulnet-backup.timer`, daily `pg_dump` to `/var/backups/sismulnet`, 14 days kept |
| Node SSH | `/etc/sismulnet/ssh/` (750): `config`, pinned `known_hosts`, status and manage keys (600, user `sismulnet`) |
| Tokyo's own management address | `sismulnet-loopback.service` puts 10.8.2.2/32 on `lo`; the ssh config binds to it, and the node's sshd accepts only that source |
| Management tunnel | `wg-quick@sn-mgmt` with addresses 10.8.3.2 and 10.8.4.2, peers Auckland and Seoul only |
| HTTPS | Caddy, `deploy/tokyo/Caddyfile`; only TCP 443 is open (Azure rule `allow-https`), so the certificate uses the TLS-ALPN challenge |

`/etc/sismulnet` itself stays 755 root, as `provision-node.sh` creates it: the node's
`wg-peerctl` (running as `sismul-manage`) reads `protected-peers` there. Making the
folder private broke peer changes on Tokyo during setup.

## Rebuilding

1. Build: `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o sismulnet .`
2. Put next to `deploy/tokyo/setup.sh`: the binary, the status and manage private
   keys, `known_hosts`, the management WireGuard key as `mgmt.key`, `ssh_config`,
   `sn-mgmt.conf`, `application.json.in` (with `@DBURL@` in place of the database
   URL) and the two backup units from `deploy/control-plane/`. Keys stay outside git.
3. `sudo bash setup.sh`, then `sudo systemctl start wg-quick@sn-mgmt sismulnet`, then
   create the admin: `sudo -u sismulnet sismulnet -config /etc/sismulnet/application.json -create-admin EMAIL`
   (password on stdin). Install `Caddyfile` to `/etc/caddy/` and start Caddy.

Only one machine may use the management key at a time: the nodes follow whichever
endpoint spoke last. The codespace (`docs/CODESPACE.md`) is now only a development
environment; do not run its `start.sh` while Tokyo is the control plane.

## Limits

- If Tokyo is down, the dashboard is down. Tunnels to Auckland and Seoul keep
  working, since client traffic never passes the control plane.
- Login rate limiting sees Vercel's edge address, so failed attempts from many
  users behind the same edge count together.
