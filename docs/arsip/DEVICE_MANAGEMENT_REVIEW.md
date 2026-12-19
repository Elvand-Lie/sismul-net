# Device provisioning: approved live changes

Code checkpoint: `55843c7` preserves the verified Stage 1/3 baseline. PostgreSQL schema,
device pages, one-time configuration responses and reconciliation are implemented and
tested locally. The owner approved this exact scope, and installation plus one real
web-created device/restart/revocation test passed on 17 November 2026 (local time).
The application is on http://127.0.0.1:8081 with management enabled. The original
monitor remains on port 8080. See [measured results](DEVICE_MILESTONE.md).

## Exact proposed node changes

Run `scripts/windows/Configure-Management.ps1 -Apply` only after approval. It will:

- Create a separate protected Windows key/config directory under
  `%LOCALAPPDATA%/SismulNet/management-ssh/`; preserve an existing key and host-key pin.
- Install a new locked-password `sismul-manage` account with its own group. Its home
  and authorized_keys are root-owned. `restrict` and a forced command allow only
  the literal SSH command `manage`, which passes a bounded JSON request on stdin.
- Add an independent SSH listener at **10.8.1.1:2223**, accepting only public-key login
  by sismul-manage from **10.8.1.2**. Password/interactive/root login, PTY and forwarding
  stay disabled. The existing status identity, key, SSH config and :2222 service are
  not changed. No new firewall rule is needed under the current INPUT policy.
- Install `/usr/local/libexec/sismulnet-manage` (root:root 0755), with one sudo rule:
  `sismul-manage ALL=(root) NOPASSWD: /usr/local/libexec/sismulnet-manage ""`.
  No arguments, arbitrary command, shell, or general sudo permission is granted.
- Create root-only `/var/lib/sismulnet/managed-peers.json` for public-key ownership.
   The helper accepts only add/remove, canonical public keys, and addresses from **10.8.1.3** through **10.8.1.254**.
  It rejects unmanaged keys and address conflicts. Removing an absent, never-applied
  pending key is a harmless no-op. Ownership tombstones support lost acknowledgements.
- Persist only owned peer blocks, then use targeted `wg set ... peer ...` operations.
  It never uses global syncconf or removes unmanaged runtime peers. It preserves the
  server private-key section and existing demonstration peer. The app becomes able to
  add/remove its own peers in this range through the reconciler after approval.
- Extend the existing read-only status helper's JSON with public `allowed_ips`, after
  saving its original code in `/var/lib/sismulnet/status-reader.before-management`.
  Existing fields/permissions stay unchanged; this allows address verification.
- Enable the new service with ProtectSystem=full, a write exception for /etc/wireguard,
  read-only homes and private /tmp. The fixed root helper writes only the WireGuard
  config and its ownership manifest. Existing monitoring still uses its current service.
- Set only management target/config fields in the external application JSON. After
  restarting the device app, verify one real create/apply/revoke lifecycle through HTTP.

Review: `scripts/ubuntu/wg-manage`, `install-management.sh`,
`sshd_config_sismulnet_manager`, `sismulnet-manager-sshd.service`, and
`scripts/windows/Configure-Management.ps1`. No Windows route/firewall, forwarding/NAT,
Docker, WSL-mode or Internet-egress changes are included.

## Rollback

Before disabling management, revoke application-managed devices through the UI and
confirm revoked/absent if they should be removed. Do not restore a whole configuration
snapshot or flush peers: that could destroy concurrent/unmanaged state. Preserve the
server key, baseline peer and PostgreSQL tombstones/audit records.

Stop the device app or clear its management target, then, on owner instruction:

```bash
sudo systemctl disable --now sismulnet-manager-sshd.service
sudo mv /etc/sudoers.d/sismulnet-manage /var/lib/sismulnet/sudoers.disabled
# After stopping the new reconciler, optionally restore the old read-only status code:
sudo install -o root -g root -m 755 /var/lib/sismulnet/status-reader.before-management /usr/local/libexec/wg-peerctl
```

The existing :2222 monitor and WireGuard service keep running. Keep keys/ownership
records for recovery; package/account/key removal needs separate review. Database
rollback is to run the original monitor without the new config, retaining the additive
schema/data. No destructive down migration is provided.

## Verification

- PostgreSQL integration tests passed: constraints, concurrent allocation, reopening the
  store, idempotent migrations, lifecycle history and the HTTP one-time response.
- FakeDriver tests passed: observation/apply/remove failures, retries, false acknowledgements,
  active-peer repair, unmanaged drift protection, worker exclusion and revoke/apply races.
- Offline root-helper tests passed: baseline preservation, runtime-only unmanaged peers,
  duplicate-address rejection, invalid/protected requests and interrupted-operation retries.
- Live locked-account authentication, fixed-command rejection, sudo restrictions,
  host-key verification, real web provisioning/revocation and application restart passed.
- The original tunnel, monitor, routes and firewall rules were preserved; details and
  repeatable verification commands are in [the milestone report](DEVICE_MILESTONE.md).

No full-tunnel routing or multi-user authorization is claimed. The app is bound to
127.0.0.1 and checks form tokens, request origin and Host. Device private keys exist only
in the one-time POST response; subsequent GETs cannot recover them. Lost configs require
revocation/replacement. A live address conflict stays pending with an error rather than
deleting an unmanaged peer or silently changing an already issued client address.
