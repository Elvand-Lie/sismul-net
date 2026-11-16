param(
 [string]$ExpectedNodeEgressIPv4,
 [string]$TunnelName = 'sismul-local',
 [switch]$FullTunnel
)
$ErrorActionPreference = 'Stop'
$env:WG_HIDE_KEYS = 'always'
$wg = Join-Path $env:ProgramFiles 'WireGuard/wg.exe'
if (!(Test-Path -LiteralPath $wg)) { throw 'Install WireGuard for Windows first.' }
# Run elevated after activating the imported tunnel.
& $wg show $TunnelName
if ($LASTEXITCODE -ne 0) { throw 'WireGuard interface not available; run elevated and activate the tunnel.' }
$handshakes = & $wg show $TunnelName latest-handshakes
if ($LASTEXITCODE -ne 0) { throw 'Cannot read handshakes' }
$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$recent = @($handshakes | Where-Object {
 $fields = $_ -split '\s+'
 $stamp = [long]$fields[-1]
 $stamp -gt 0 -and $stamp -le $now -and ($now - $stamp) -le 180
})
if ($recent.Count -eq 0) { throw 'No recent handshake. Generate traffic then retry.' }
$before = @{}
$transfers = & $wg show $TunnelName transfer
if ($LASTEXITCODE -ne 0) { throw 'Cannot read transfer counters' }
foreach ($line in $transfers) {
 $fields = $line -split '\s+'
 $before[$fields[0]] = @([uint64]$fields[1], [uint64]$fields[2])
}
& ping.exe -n 3 -w 3000 10.8.1.1
if ($LASTEXITCODE -ne 0) { throw 'Tunnel gateway ping failed' }
$transfers = & $wg show $TunnelName transfer
if ($LASTEXITCODE -ne 0) { throw 'Cannot read final transfer counters' }
$increased = $false
foreach ($line in $transfers) {
 $fields = $line -split '\s+'
 $previous = $before[$fields[0]]
 if ($null -ne $previous -and [uint64]$fields[1] -gt $previous[0] -and [uint64]$fields[2] -gt $previous[1]) {
  $increased = $true
 }
 Write-Host "Peer $($fields[0]): received $($fields[1]) bytes, sent $($fields[2]) bytes"
}
if (!$increased) { throw 'No peer showed increasing receive and transmit counters during the ping' }
if ($FullTunnel) {
 if (!$ExpectedNodeEgressIPv4) { throw "Full-tunnel verification requires -ExpectedNodeEgressIPv4" }
 $egress = (& curl.exe -4 --fail --silent --show-error --max-time 15 https://api.ipify.org)
 if ($LASTEXITCODE -ne 0) { throw 'Internet IPv4 egress lookup failed' }
 if ($egress.Trim() -ne $ExpectedNodeEgressIPv4) { throw "Egress mismatch: $egress" }
 Resolve-DnsName example.com -ErrorAction Stop | Out-Null
 Write-Host "PASS: recent handshake, gateway ping, DNS and IPv4 egress $egress"
} else { Write-Host 'PASS: recent handshake, gateway ping and increasing transfer counters. Split tunnel does not test Internet egress through the Ubuntu node.' }
