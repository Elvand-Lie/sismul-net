# Milestone report - 2026-11-17 (Asia/Bangkok)

Stages 1 and 3 are working on the existing Ubuntu 24.04.4 WSL2 instance. No dedicated
VM or Singapore VPS exists. The [Stage 1 report](STAGE1_VERIFICATION.md) is preserved;
the [Stage 3 report](STAGE3_VERIFICATION.md) records real restricted SSH and dashboard checks.

## Implemented and verified on the actual prototype

- Real Windows-to-WSL WireGuard split tunnel: recent handshake, 3/3 gateway ping replies,
  and increasing RX/TX counters. Server/client keys survive repeated provisioning.
- Existing Go app and device preview form preserved. The loopback-only dashboard and
  JSON endpoint use SSHDriver through NodeDriver to display actual interface/service
  state, peer count, UTC handshake timestamps and public traffic counters.
- Restricted SSH on 10.8.1.1:2222 accepts only the status account from 10.8.1.2.
  Public-key login succeeds with its password still locked. Arbitrary commands,
  password/interactive authentication, untrusted host keys and general sudo are denied.
- Default SSH service/socket were confirmed unused before masking and remain inactive.
  Effective sshd and sudo permissions were checked. Mask rollback is documented in
  STAGE3_ROLLBACK.md; no authentication restriction was weakened to make login work.
- Client VPN and monitoring private keys remain outside the workspace. Host-key pinning
  stays enabled. No private key/configuration contents were printed in diagnostics.
- Stage 3 preserved the WireGuard configuration checksum/key, tunnel address and peers;
  Windows routes/firewall; Linux firewall rule order, forwarding, NAT and Docker rules;
  WSL NAT mode; and the original Stage 1 report checksum. A fresh tunnel check still passed.

## Local checks

Go tests, vet/build, PowerShell parsing, Linux shell syntax and seven Python helper tests
passed. Tests cover key/config validation, truthful unknown/error states, dashboard
fields, peer conflicts, read failures and explicit-apply guards. A direct actual node
snapshot was also parsed separately. Live SSH/HTTP evidence is distinct from these tests.

AGENTS.md records the agreed code standards. The implementation retains its small Go
packages and read-only NodeDriver; no new Go framework/dependency was added. Preparation
fixed failed reads being mistaken for down interfaces. Windows setup now uses direct
WSL execution for path conversion and preserves/validates an existing directory ACL.

## Pending / not verified

Stage 2 forwarding/NAT additions and full Internet egress require separate approval.
Cold-boot/WSL restart behavior, external VPS/Singapore deployment and public inbound
reachability remain unverified. Monitoring uses the VPN, so a down tunnel makes it
unreachable rather than providing independent management-path diagnostics.

PostgreSQL schema, authentication, real web device provisioning/revoke, desired-state
reconciliation and IPv6 remain deferred. The device form is a preview, not a provisioning
claim. PostgreSQL was not modified. This is a supervised local demo with the app bound
to 127.0.0.1, not a publicly exposed control plane.
