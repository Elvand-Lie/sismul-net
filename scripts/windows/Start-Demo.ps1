param(
 [string]$Distribution = 'Ubuntu',
 [string]$ApplicationConfig = (Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'),
 [switch]$CheckOnly,
 [switch]$RestartApps
)
$ErrorActionPreference = 'Stop'
if ($CheckOnly -and $RestartApps) { throw 'Choose CheckOnly or RestartApps' }
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$output = Join-Path $root 'tmp/demo'
$config = Get-Content -LiteralPath $ApplicationConfig -Raw | ConvertFrom-Json
if ($config.listen -ne '127.0.0.1:8081' -or @($config.nodes).Count -ne 1 -or $config.nodes[0].id -ne 'local-1') { throw 'This launcher expects the reviewed local-1 demo on 127.0.0.1:8081' }
$node = $config.nodes[0]
if (!$node.status_config -or !$node.status_target -or !$node.management_config -or !$node.management_target) { throw 'The reviewed status and management identities must already be configured' }
if ($CheckOnly) {
 $running = ((& wsl --list --running --quiet) -join '').Replace([string][char]0,'')
 if ($running -notmatch [regex]::Escape($Distribution)) { throw 'WSL is stopped; CheckOnly will not start it' }
}
# Starting the installed distro uses its existing enabled services; no installer is run.
& wsl -d $Distribution --exec true
if ($LASTEXITCODE -ne 0) { throw 'Cannot start/access the existing WSL distribution' }
# WSL stops an idle distribution, which takes the node's SSH listeners and
# reconciler target down with it. A hidden `sleep infinity` session keeps it running.
$keepalivePid = Join-Path $output 'wsl-keepalive.pid'
$keepalive = $null
if (Test-Path -LiteralPath $keepalivePid) {
 $keepalive = Get-Process -Id ([int](Get-Content -LiteralPath $keepalivePid)) -ErrorAction SilentlyContinue
 if ($keepalive -and $keepalive.ProcessName -ne 'wsl') { $keepalive = $null }
}
if (!$keepalive -and !$CheckOnly) {
 New-Item -ItemType Directory -Force -Path $output | Out-Null
 $keepalive = Start-Process wsl.exe -ArgumentList '-d',$Distribution,'--exec','sleep','infinity' -WindowStyle Hidden -PassThru
 $keepalive.Id | Set-Content -LiteralPath $keepalivePid
}
$services = @('wg-quick@wg0.service','sismulnet-firewall.service','sismulnet-sshd.service','sismulnet-manager-sshd.service')
$deadline = [DateTime]::UtcNow.AddSeconds(30)
foreach ($service in $services) {
 & wsl -d $Distribution --exec systemctl is-enabled --quiet $service
 if ($LASTEXITCODE -ne 0) { throw "$service is not enabled for startup; review before changing it" }
 do {
  & wsl -d $Distribution --exec systemctl is-active --quiet $service
  if ($LASTEXITCODE -eq 0) { break }
  if ($CheckOnly -or [DateTime]::UtcNow -ge $deadline) { throw "$service is down. Inspect systemctl status; this script will not reconfigure networking" }
  Start-Sleep -Seconds 1
 } while ($true)
}
$endpoint = & (Join-Path $PSScriptRoot 'Get-NodeEndpoint.ps1') -Distribution $Distribution -ApplicationConfig $ApplicationConfig -RequireMatch
Write-Host "Verified node identity and current endpoint $($endpoint.ObservedEndpoint)"
$tunnel = Get-Service -Name 'WireGuardTunnel$sismul-local'
if ($tunnel.Status -ne 'Running') { throw 'Original Windows tunnel is stopped. Activation needs review; no route will be added automatically' }
$postgres = Get-Service -Name 'postgresql-x64-17'
if ($postgres.Status -ne 'Running') {
 if ($CheckOnly) { throw 'PostgreSQL is stopped' }
 Start-Service -Name $postgres.Name
 $postgres.WaitForStatus('Running',[TimeSpan]::FromSeconds(20))
}
# After the node restarts, the Windows tunnel needs a fresh handshake (up to one
# keepalive interval) before 10.8.1.1 is reachable, so retry briefly.
$deadline = [DateTime]::UtcNow.AddSeconds(40)
do {
 $statusText = & ssh -F $node.status_config -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ClearAllForwardings=yes -o ConnectTimeout=5 $node.status_target status
 if ($LASTEXITCODE -eq 0) { break }
 Start-Sleep -Seconds 2
} while ([DateTime]::UtcNow -lt $deadline)
if ($LASTEXITCODE -ne 0) { throw 'Pinned monitoring SSH failed; do not replace known_hosts or broaden permissions' }
$before = ($statusText -join "`n") | ConvertFrom-Json
if (!$before.interface_up -or !$before.service_active -or $before.public_key -ne $node.public_key) { throw 'SSH reported an unexpected node identity/state' }
$demoPeer = @($before.peers | Where-Object { $_.allowed_ips -eq '10.8.1.2/32' })
if ($demoPeer.Count -ne 1) { throw 'Original demonstration peer is missing or ambiguous' }
& ping.exe -n 3 -w 2000 10.8.1.1 | Out-Host
if ($LASTEXITCODE -ne 0) { throw 'Original gateway ping failed' }
$afterText = & ssh -F $node.status_config -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ClearAllForwardings=yes -o ConnectTimeout=5 $node.status_target status
if ($LASTEXITCODE -ne 0) { throw 'Final monitoring observation failed' }
$after = ($afterText -join "`n") | ConvertFrom-Json
$peer = @($after.peers | Where-Object { $_.public_key -eq $demoPeer[0].public_key })
$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
if ($peer.Count -ne 1 -or $peer[0].latest_handshake -le 0 -or $peer[0].latest_handshake -gt $now -or ($now-$peer[0].latest_handshake) -gt 180) { throw 'Original peer has no recent real handshake' }
if ($peer[0].receive_bytes -le $demoPeer[0].receive_bytes -or $peer[0].transmit_bytes -le $demoPeer[0].transmit_bytes) { throw 'No increasing RX/TX counters during the tunnel check' }
Write-Host 'PASS: original tunnel, gateway ping, recent handshake and increasing node RX/TX counters'
# This invalid operation verifies the separate key without changing any peer.
$reply = '{"operation":"invalid","public_key":"invalid","address":"10.8.1.3"}' | & ssh -F $node.management_config -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ClearAllForwardings=yes -o ConnectTimeout=5 $node.management_target manage
if ($LASTEXITCODE -ne 1 -or (($reply -join "`n") | ConvertFrom-Json).error -ne 'invalid_request') { throw 'Restricted management path did not reject the validation probe as expected' }

# The control plane is the only dashboard (:8081). Accept only our own binary there;
# the retired :8080 monitor is stopped if it is still running from this repository.
function Get-DemoProcess([int]$Port) {
 $listener = @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue)
 if (!$listener.Count) { return $null }
 if ($listener.Count -ne 1 -or $listener[0].LocalAddress -ne '127.0.0.1') { throw "Unexpected listener on port $Port" }
 $process = Get-Process -Id $listener[0].OwningProcess
 $path = $process.Path
 if (!$path -or !$path.StartsWith((Join-Path $root 'tmp/'),[StringComparison]::OrdinalIgnoreCase) -or [IO.Path]::GetFileNameWithoutExtension($path) -notmatch '^(sismulnet|device-app|sismulnet-demo-.*)$') { throw "Port $Port belongs to an unrecognized process; preserved" }
 return $process
}
$legacy = Get-DemoProcess 8080
if ($legacy -and !$CheckOnly) { Stop-Process -Id $legacy.Id; $legacy.WaitForExit(); Write-Host 'Stopped the retired :8080 monitor' }
$app = Get-DemoProcess 8081
$needsStart = $RestartApps -or !$app
if ($CheckOnly -and $needsStart) { throw 'The control plane is stopped; CheckOnly will not start it' }
if (!$CheckOnly -and $needsStart) {
 New-Item -ItemType Directory -Force -Path $output | Out-Null
 $binary = Join-Path $output ("sismulnet-demo-"+[Guid]::NewGuid().ToString('N')+'.exe')
 Push-Location $root
 try { & go build -o $binary .; if ($LASTEXITCODE -ne 0) { throw 'Build failed; existing app preserved' } } finally { Pop-Location }
 if ($app) { Stop-Process -Id $app.Id; $app.WaitForExit() }
 $start = @{FilePath=$binary; WorkingDirectory=$root; WindowStyle='Hidden'; PassThru=$true; ArgumentList=@('-config',('"'+$ApplicationConfig+'"')); RedirectStandardOutput=(Join-Path $output '8081.stdout.log'); RedirectStandardError=(Join-Path $output '8081.stderr.log')}
 $process = Start-Process @start
 $process.Id | Set-Content (Join-Path $output '8081.pid')
}
$ready = $false
for ($attempt=0; $attempt -lt 20; $attempt++) {
 try {
  # The authenticated control plane exposes only an anonymous health probe.
  $health = Invoke-RestMethod 'http://127.0.0.1:8081/healthz' -TimeoutSec 10
  $observed = @($health.nodes | Where-Object { $_.id -eq $node.id })[0]
  $page = Invoke-WebRequest 'http://127.0.0.1:8081/login' -UseBasicParsing -TimeoutSec 10
  if (!$observed -or $observed.state -ne 'operational' -or !$observed.observed -or $observed.public_key -ne $node.public_key) { throw 'Unexpected node observation' }
  if ($page.StatusCode -ne 200) { throw 'Control plane unavailable' }
  $ready = $true; break
 } catch { if ($CheckOnly) { throw 'Control plane or database check failed' }; Start-Sleep -Seconds 1 }
}
if (!$ready) { throw 'Control plane failed readiness; inspect tmp/demo/8081.stderr.log (do not print external configs)' }
Write-Host "PASS: http://127.0.0.1:8081 operational; real peer count $($observed.peer_count)"
Write-Host 'Demo ready. No key, endpoint, SSH permission, firewall, route, NAT or WSL mode was changed.'
