# University demonstration

The real node is the Ubuntu WSL2 instance on this laptop (not a VPS, not Singapore).
The control plane is **http://127.0.0.1:8081**. The old :8080 monitor was retired;
its functions are on the admin pages. Keep the laptop awake and avoid Docker
restarts or network changes during the presentation.

## Start and check

From PowerShell in `C:\sismul-net` (PostgreSQL must be running; starting the
`postgresql-x64-17` service needs an elevated shell):

```powershell
.\scripts\windows\Start-Demo.ps1             # start missing parts, then verify everything
.\scripts\windows\Start-Demo.ps1 -CheckOnly  # verify only
.\scripts\windows\Start-Demo.ps1 -RestartApps
```

The launcher starts the WSL distribution and keeps it running (`tmp/demo/wsl-keepalive.pid`),
checks the node services, verifies the node identity and endpoint, the pinned status
SSH and the management command restriction, the Windows tunnel (gateway ping, recent
handshake, increasing counters), then starts or reuses the control plane and checks
`/healthz`. It never installs anything or changes keys, firewall, routes or endpoints.

Sign in with `admin@sismulnet.local` and the password in
`%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt` (do not project it).

## Ten-minute walkthrough

1. **About** (no login needed): purpose, architecture, team. **Sign in.**
2. **Nodes & drift**: tiles, topology diagram, region card (operational, Internet egress),
   the `.2` management peer listed as *protected* drift, removal history, audit events.
3. **Users**: create a demo user; explain roles, deactivation and the audit trail.
4. Sign in as the demo user in a private window. **Add device**: name, type icon,
   region, *All Internet traffic*. The one-time page shows the QR code and config;
   the status card turns from `pending` to `active` by itself (HTMX) once the node
   confirms. Never project the QR/config of a device you will keep.
5. Show real traffic without a second machine: run the live test, which issues a
   device, sends DNS and HTTPS through the node, and proves isolation and revocation:
   `python scripts\live-e2e.py` (about one minute, 40 checks).
6. **Revoke** a device: confirm dialog → `revoking` → `revoked` without reloading.
7. Back as admin: transfer chart and the audit log show the whole lifecycle.

Node commands (read-only):

```powershell
wsl -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/verify-node.sh
wsl -d Ubuntu -u root --exec wg show wg0 allowed-ips
ssh -F "$env:LOCALAPPDATA/SismulNet/ssh/config" -T sismul-local-status status
```

## Recovery

Run `Start-Demo.ps1` again first: it recovers a stopped or restarted WSL distribution,
including a leftover `wg0` from an earlier boot (the node's wg-quick drop-in removes
it and restores managed peers). This was rehearsed with `wsl --terminate` and
`wsl --shutdown` (see `docs/FINAL_VERIFICATION.md`). If the control plane crashed:
`-RestartApps`; desired state in PostgreSQL resumes automatically.

Diagnose without reinstalling:

```powershell
Get-Service postgresql-x64-17,'WireGuardTunnel$sismul-local'
wsl -d Ubuntu --exec systemctl status wg-quick@wg0 sismulnet-firewall sismulnet-sshd sismulnet-manager-sshd --no-pager
Get-Content tmp\demo\8081.stderr.log -Tail 20
.\scripts\windows\Get-NodeEndpoint.ps1
```

Do not run provisioning, change permissions, delete `known_hosts` or activate a second
overlapping Windows tunnel as a workaround. `Configure-NodeAccess.ps1 -Apply` is safe
to rerun (it changes nothing on a configured system) and is the supported way to
rebuild node access.

WSL uses a NAT network; its eth0 address could change, in which case the launcher
stops with an endpoint mismatch.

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

