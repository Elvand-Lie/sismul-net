# Device milestone: verified local node

Verified on **17 November 2026 (UTC+7)** using the real Ubuntu WSL2 node.
Dashboard: http://127.0.0.1:8081. Original monitor: http://127.0.0.1:8080.
Baseline Git checkpoint: `55843c7`. Original Stage 1/3 reports are unchanged.

## Implemented and verified on the live node

- PostgreSQL is the source of truth: additive migration, users/devices/nodes/peers,
  lifecycle history, transactional address allocation and uniqueness constraints.
  Dedicated app/test databases use a non-superuser role. Existing database
  authentication settings were preserved; credentials remain outside the repository.
- The real HTTP create form committed device **1**, address **10.8.1.3/32**, as
  `pending`. The reconciler applied it through the separate management SSH identity
  and confirmed its public key/address in actual WireGuard status before committing
  `active`. SQL event timestamps are 04:12:50.591 and 04:12:50.661 respectively
  (PostgreSQL transaction timestamps). Real peer count increased from one to two.
- The one-time POST response had `Cache-Control: no-store`. Native Windows `wg pubkey`
  confirmed its generated keypair. Its split configuration used the actual server key
  and endpoint, with `AllowedIPs = 10.8.1.0/24`. Private material stayed in the response
  and verification-process memory; no private/config columns exist in the database.
  Subsequent detail requests could not retrieve it.
- The device application process was stopped and restarted (PID 25392 → 17076).
  The same SQL device, active state and real peer survived. The lost configuration
  remained unretrievable; replacement requires revoking and registering again.
- HTTP revoke committed `revoking`. The reconciler removed the actual peer, confirmed
  absence, then committed `revoked`. SQL event timestamps are 04:21:03.402 and
  04:21:03.471; all four lifecycle events remain. Final real peer count is **one**,
  the original demonstration peer.
- Unmanaged peer `.2` appeared as drift and was never adopted or deleted. The persistent
  WireGuard configuration checksum after revocation exactly matched the initial checksum.
- The new locked-password account authenticated with its dedicated key at
  **10.8.1.1:2223**, limited to source **10.8.1.2**. Eleven live permission checks passed:
  fixed-command rejection, no general sudo or helper arguments, no server-config read,
  public-key-only settings, rejection without a key, and rejection of untrusted host keys.
  The original :2222 status account, identity, listener and sudo scope remain intact.

The newly generated device configuration was **not activated** on Windows. Provisioning
and revocation are verified; a handshake for that new device is not claimed. The original
Windows tunnel was reverified: **3/3 gateway pings, 0% loss**, recent handshake
`2026-11-16T21:22:00Z`, and increasing actual Ubuntu wg0 counters during the Windows test
(RX +2,096 bytes, TX +2,496 bytes, including monitoring traffic). Both dashboards reported
operational/interface-up/one peer. Linux firewall rule order/NAT/Docker, forwarding state,
WSL mode, existing SSH configurations, protected Windows files, Windows firewall and IPv4
routes matched the saved baseline. No Hyper-V firewall change was made.

## Local automated tests

Go tests, vet and build passed. The PostgreSQL suite used real isolated schemas in
`sismulnet_test`, with FakeDriver for node mutations. It covers lifecycle/history,
reopening persisted data, idempotent migration, concurrent allocation, duplicate address
and active-assignment rejection, reserved addresses, observation/apply/remove failures,
retry, false acknowledgements, worker exclusion, repair, disabled/wrong-identity nodes,
revoke/apply races, fair retries, and HTTP one-time delivery/CSRF.

All **11 Ubuntu helper tests** passed, using temporary files and fake wg operations.
They cover baseline preservation, unmanaged runtime peers, conflicts, protected inputs
and interrupted-operation retries. Failure injection was offline; the live node was not
deliberately disconnected. A temporary `go run` verification timeout was resolved by
building the snapshot helper once; the application and database remained healthy.

## Repeat the demonstration

Use the existing :8081 process, or stop only that app after checking its executable path:

```powershell
cd C:\sismul-net
go run . -config "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"

# The existing read-only identity returns real public peer observations.
ssh -F "$env:LOCALAPPDATA/SismulNet/ssh/config" sismul-local-status status
ping.exe -n 3 10.8.1.1

# Full Windows-side tunnel verification requires an elevated PowerShell.
.\scripts\windows\Verify-Tunnel.ps1

$env:SISMULNET_TEST_CONFIG = Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'
go test ./... -count=1 -timeout 90s
go vet ./...
go build ./...
wsl -d Ubuntu --exec python3 -m unittest discover -s /mnt/c/sismul-net/scripts/ubuntu -p 'test_*.py' -v
```

Without the external test config, PostgreSQL integration tests explicitly skip.
On Ubuntu, `sudo wg show wg0 latest-handshakes`, `sudo wg show wg0 allowed-ips` and
`sudo wg show wg0 transfer` show public evidence without dumping private configuration.
Add a named device, save its one-time configuration, open its detail page, then revoke.
The UI separates provisioning from recent handshake activity. Do not import/activate an
additional overlapping Windows tunnel while the original demo tunnel is running.

Approved installation and rollback: [management review](DEVICE_MANAGEMENT_REVIEW.md).
Installation is repeatable with `scripts/windows/Configure-Management.ps1 -Apply` and
preserves existing keys. External app configuration is under
`LOCALAPPDATA/SismulNet/control-plane`; the new SSH identity is under `management-ssh`.
Local, secret-free evidence is under ignored `tmp/device-milestone/`.

This is a localhost operator prototype. Multi-user authentication, Internet egress,
external VPS deployment and a newly provisioned client's handshake remain unverified.
WSL's endpoint may change after restart; review endpoint changes before issuing configs.
