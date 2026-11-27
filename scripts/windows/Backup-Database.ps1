# Creates a pg_dump custom-format backup of the SismulNet database.
# The password from the external application config is passed to pg_dump through
# PGPASSWORD for this process only; it never appears in arguments, logs or output.
# Restore (into an empty database, after review):
#   pg_restore --clean --if-exists --no-owner -d <database> <backup.dump>
param(
 [string]$ApplicationConfig = (Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'),
 [string]$Destination = (Join-Path $env:LOCALAPPDATA 'SismulNet/backups'),
 [string]$PgDump = (Join-Path $env:ProgramFiles 'PostgreSQL/17/bin/pg_dump.exe'),
 [int]$Keep = 14
)
$ErrorActionPreference = 'Stop'
if (!(Test-Path -LiteralPath $PgDump)) { throw 'pg_dump not found; pass -PgDump' }
$config = Get-Content -LiteralPath $ApplicationConfig -Raw | ConvertFrom-Json
$uri = [Uri]$config.database_url
if ($uri.Scheme -notin 'postgres','postgresql') { throw 'Unsupported database_url' }
$credentials = $uri.UserInfo.Split(':',2)
$database = $uri.AbsolutePath.TrimStart('/')
if (!$database -or $credentials.Count -ne 2) { throw 'database_url must name a database, user and password' }
$port = if ($uri.Port -gt 0) { $uri.Port } else { 5432 }

# Backups contain account data and session hashes: keep them in a user-only directory.
if (!(Test-Path -LiteralPath $Destination)) {
 New-Item -ItemType Directory -Path $Destination | Out-Null
 & icacls $Destination /inheritance:r /grant:r "$($env:USERNAME):(OI)(CI)F" 'SYSTEM:(OI)(CI)F' | Out-Null
}
$file = Join-Path $Destination ("sismulnet-{0}.dump" -f (Get-Date -Format 'yyyyMMdd-HHmmss'))
$saved = $env:PGPASSWORD
try {
 $env:PGPASSWORD = [Uri]::UnescapeDataString($credentials[1])
 & $PgDump --format=custom --no-password --host $uri.Host --port $port --username ([Uri]::UnescapeDataString($credentials[0])) --file $file $database
 if ($LASTEXITCODE -ne 0) { throw 'pg_dump failed; no backup written' }
} finally { $env:PGPASSWORD = $saved }

Get-ChildItem -LiteralPath $Destination -Filter 'sismulnet-*.dump' | Sort-Object LastWriteTime -Descending | Select-Object -Skip $Keep | Remove-Item
$size = (Get-Item -LiteralPath $file).Length
Write-Host "Backup written: $file ($size bytes)"
# To schedule daily (review first; this registers a Windows task):
#   $action = New-ScheduledTaskAction -Execute powershell.exe -Argument "-NoProfile -File `"$PSCommandPath`""
#   Register-ScheduledTask -TaskName 'SismulNet backup' -Action $action -Trigger (New-ScheduledTaskTrigger -Daily -At 2am)
