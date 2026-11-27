param(
 [string]$Distribution = 'Ubuntu',
 [string]$ApplicationConfig = (Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'),
 [string]$ClientConfig = (Join-Path $env:LOCALAPPDATA 'SismulNet/clients/sismul-local/sismul-local.conf'),
 [switch]$RequireMatch
)
$ErrorActionPreference = 'Stop'
# Read public observations only. Never emit the complete client or application config.
$addresses = & wsl -d $Distribution --exec ip -j -4 address show dev eth0
if ($LASTEXITCODE -ne 0) { throw 'Cannot discover the WSL eth0 address' }
$ips = @((($addresses -join "`n") | ConvertFrom-Json).addr_info | Where-Object { $_.scope -eq 'global' } | ForEach-Object { $_.local })
if ($ips.Count -ne 1) { throw 'Expected one eth0 IPv4 address; review the actual node network' }
$statusText = & wsl -d $Distribution -u root --exec /usr/local/libexec/sismulnet-peerctl status
if ($LASTEXITCODE -ne 0) { throw 'Cannot observe the existing WireGuard interface' }
$status = ($statusText -join "`n") | ConvertFrom-Json
$config = Get-Content -LiteralPath $ApplicationConfig -Raw | ConvertFrom-Json
$nodes = @($config.nodes | Where-Object { $_.id -eq 'local-1' })
if ($nodes.Count -ne 1 -or !$status.interface_up -or !$status.service_active -or $nodes[0].public_key -ne $status.public_key) { throw 'Node identity or service differs; preserve keys and investigate' }
$client = [IO.File]::ReadAllText($ClientConfig)
$endpoints = [regex]::Matches($client, '(?m)^Endpoint\s*=\s*([^\r\n]+)')
$serverKeys = [regex]::Matches($client, '(?m)^PublicKey\s*=\s*([^\r\n]+)')
if ($endpoints.Count -ne 1 -or $serverKeys.Count -ne 1 -or $serverKeys[0].Groups[1].Value.Trim() -ne $status.public_key) { throw 'Original client server identity differs; do not regenerate keys' }
$observed = "$($ips[0]):$($status.listen_port)"
$clientEndpoint = $endpoints[0].Groups[1].Value.Trim()
$result = [pscustomobject]@{
 ObservedEndpoint = $observed
 ClientEndpoint = $clientEndpoint
 ApplicationEndpoint = $nodes[0].endpoint
 ServerPublicKey = $status.public_key
 Matches = ($clientEndpoint -eq $observed -and $nodes[0].endpoint -eq $observed)
}
if ($RequireMatch -and !$result.Matches) {
 throw "Endpoint mismatch: observed $observed. Read docs/DEMO.md recovery; no configuration was changed."
}
$result
