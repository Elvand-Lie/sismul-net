# University demonstration

Use the existing Windows → Ubuntu WSL2 split tunnel. No Singapore VPS is deployed.
Keep the laptop awake and avoid WSL shutdown, Docker restarts and network changes
during the presentation. Device management is on **http://127.0.0.1:8081**;
**http://127.0.0.1:8080** is the original read-only monitor with a legacy preview form.

## One-time upgrade to the authenticated control plane

The :8081 app now requires sign-in. Its schema version 2 migration runs automatically
and keeps every existing device, peer and lifecycle event; the version 1 local operator
(owner of those devices) becomes the first admin. Give it a login once, with PostgreSQL
running (the password is read without echo and never passed as an argument):

```powershell
go run . -config "$env:LOCALAPPDATA/SismulNet/control-plane/application.json" -create-admin you@example.com -admin-name "Your name"
.\scripts\windows\Start-Demo.ps1 -RestartApps
```

The launcher now checks the anonymous `GET /healthz` probe on :8081, so `-CheckOnly`
fails against an old :8081 process until the apps are restarted once.

## Start and check

From PowerShell in `C:\sismul-net`:

```powershell
.\scripts\windows\Start-Demo.ps1
# Later, verify again without starting applications/services:
.\scripts\windows\Start-Demo.ps1 -CheckOnly
```

The launcher starts/accesses the existing WSL distribution, checks its enabled services,
starts PostgreSQL if stopped, and builds/starts missing dashboards. Starting PostgreSQL
requires an elevated PowerShell if it is stopped; its Manual startup setting is preserved.
Healthy running apps are reused. No install, tunnel activation, key generation, permission
change, firewall/routing edit or endpoint repair is performed. It stops on an endpoint
mismatch or failed observation. Expect gateway ping success, a recent real handshake,
increasing wg0 RX/TX counters, and both dashboards reporting `operational`.

If just the Go apps need restarting, this builds successfully before stopping only
recognized demo processes under this repository's `tmp` directory:

```powershell
.\scripts\windows\Start-Demo.ps1 -RestartApps
```

App PID files and sanitized logs are in `tmp/demo/8080.*` and `8081.*`.
Unknown port owners are preserved. Do not kill a port owner without inspecting it.
The :8081 control plane requires a login; the legacy :8080 monitor still has none.
Keep both apps on loopback.

## Five-minute walkthrough

1. Sign in to :8081 as admin. Show **Nodes & drift** (topology, node health, the `.2`
   drift peer, audit log) and the :8080 monitor with real interface status and handshake.
2. Select **Add device**, enter a name, pick a device type and choose **Local WSL2 prototype**.
3. The create response shows committed `pending`, the QR code and the private config once.
   Download it outside the repository; never project or photograph the QR code or the
   private-key contents. The status card updates by itself (HTMX polling).
4. Select **I saved it — view device**. Expect `active` after actual node
   confirmation, usually within a few seconds. `never seen` activity is correct until
   that client handshakes. The original `.2` peer remains unmanaged drift.
5. Show the real extra peer using the status command below. Click **Revoke device**:
   first `revoking`, then `revoked` only after confirmed real peer removal.
6. Show the lifecycle history and the return to the baseline peer count. Lost configs
   require replacement; they cannot be downloaded again. Do not activate another
   overlapping tunnel on this Windows laptop.

```powershell
ssh -F "$env:LOCALAPPDATA/SismulNet/ssh/config" -T sismul-local-status status
wsl -d Ubuntu -u root --exec wg show wg0 allowed-ips
wsl -d Ubuntu -u root --exec wg show wg0 latest-handshakes
wsl -d Ubuntu -u root --exec wg show wg0 transfer
```

## Recovery

First run `Start-Demo.ps1 -CheckOnly`. Diagnose without reinstalling or regenerating:

```powershell
Get-Service postgresql-x64-17,'WireGuardTunnel$sismul-local'
wsl -d Ubuntu --exec systemctl status wg-quick@wg0 sismulnet-firewall sismulnet-sshd sismulnet-manager-sshd --no-pager
wsl -d Ubuntu --exec journalctl -u sismulnet-sshd -u sismulnet-manager-sshd -n 25 --no-pager
.\scripts\windows\Get-NodeEndpoint.ps1
```

An ordinary stopped PostgreSQL service can be started with `Start-Service postgresql-x64-17`
in elevated PowerShell, then rerun the launcher. A failed Go app can be restarted as above.
The new SQL connection pool and reconciler resume from persisted desired state. If a node
service or original tunnel is down, inspect its error first; do not run provisioning,
unmask default SSH, change permissions or activate a second tunnel as a workaround.

WSL uses a separate NAT network; its eth0 address must be rediscovered, not assumed.
Our helper selects eth0 explicitly rather than Docker/wg0 addresses from `hostname -I`.
See [Microsoft's WSL networking documentation](https://learn.microsoft.com/en-us/windows/wsl/networking).

### Endpoint-only repair — review and approval required before applying

After a WSL address change, the discovery command is read-only and checks the same
server public key. Keep the existing private keys, `.2` peer and pinned SSH host keys.
The following proposed repair changes only the original client's endpoint and public
app/SQL endpoint metadata. It does not restart the tunnel or edit routes. **It has not
been applied or verified against a changed WSL address.** Review the observed old/new
values with the owner first. Do not use a stored example address.

After approval, in elevated PowerShell:

```powershell
$e = .\scripts\windows\Get-NodeEndpoint.ps1
$wg = Join-Path $env:ProgramFiles 'WireGuard/wg.exe'
& $wg set sismul-local peer $e.ServerPublicKey endpoint $e.ObservedEndpoint
if ($LASTEXITCODE -ne 0) { throw 'Runtime endpoint repair failed; stop here' }
ping.exe -n 3 10.8.1.1
if ($LASTEXITCODE -ne 0) { throw 'Tunnel still unavailable; stop before persisting changes' }

# Save only the Endpoint line; replace atomically in the protected external directory.
$path = Join-Path $env:LOCALAPPDATA 'SismulNet/clients/sismul-local/sismul-local.conf'
$text = [IO.File]::ReadAllText($path)
if ([regex]::Matches($text,'(?m)^Endpoint\s*=.*$').Count -ne 1) { throw 'Unexpected client config' }
$updated = [regex]::Replace($text,'(?m)^Endpoint\s*=([^\r\n]+)',('Endpoint = '+$e.ObservedEndpoint))
$temp = $path+'.endpoint-tmp'
if (Test-Path -LiteralPath $temp) { throw 'Existing recovery temp file needs inspection' }
[IO.File]::WriteAllText($temp,$updated,[Text.UTF8Encoding]::new($false))
[IO.File]::Replace($temp,$path,($path+'.before-endpoint-'+[Guid]::NewGuid().ToString('N')))

$appConfig = Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'
go run . -config $appConfig -refresh-endpoint $e.ObservedEndpoint # preview only
# Only after successful preview:
go run . -config $appConfig -refresh-endpoint $e.ObservedEndpoint -apply-endpoint
.\scripts\windows\Start-Demo.ps1 -CheckOnly
```

The metadata command authenticates through the original pinned status identity and
guards the SQL update with the expected server key and old endpoint. SQL commits first;
if the external file update fails, rerun the same command to finish the repair. It never
changes device keys or retrieves private configs. Update only `Endpoint` in previously
exported client files too. Keep secret backups in their protected directory, outside Git.
For rollback, use the same procedure with the previous endpoint **only if rediscovery
confirms that address belongs to this node**. A host-key mismatch requires investigation,
not deleting known_hosts. Stop if `.2`, server identity or permissions differ.

## Verification recorded this rehearsal

- Both real dashboards and launcher default/check-only/restart modes passed. Both Go
  apps restarted with device **2** active; SQL and actual peer survived. The full HTTP
  `pending → active → revoking → revoked` workflow passed; final peer count is one.
- The original tunnel passed 3/3 gateway pings, recent handshakes and increasing real
  node counters. The original status and management command restrictions still passed.
- Go tests (including real PostgreSQL/FakeDriver and endpoint-repair guards), vet,
  build and 11 offline Ubuntu helper tests passed. Endpoint mismatch/wrong identity
  checks failed closed. The endpoint update was previewed against the current node;
  metadata apply/retry was tested only in the isolated PostgreSQL test schema.
- Persistent server config, original client/status files, Linux firewall/NAT/Docker,
  Windows firewall/routes and the earlier verification reports matched the baseline.
- A newly web-issued Linux client subsequently passed a fresh handshake, 3/3 isolated
  gateway pings, dashboard activity and loss of access after revocation. Its temporary
  interface, namespace and secrets were removed; see [the client report](CLIENT_TEST_VERIFICATION.md).
- WSL systemd and all four enabled Linux units were inspected. **WSL shutdown/reboot,
  changed-address repair and stopped-database cold start remain unverified.**
  No disruptive restart was attempted. A WSL restart rehearsal needs a
  separate maintenance approval because it also interrupts Docker and the management VPN.

Completed client isolation test: [review](CLIENT_TEST_REVIEW.md) and [results](CLIENT_TEST_VERIFICATION.md).
Unapplied Internet-egress proposal: [Stage 2 review](STAGE2_REVIEW.md).
