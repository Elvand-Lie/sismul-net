# Restores a Backup-Database.ps1 dump into a NEW database and prints row counts, so a
# backup can be verified (or a recovery prepared) without touching the live database.
# The target must not exist. To recover, stop the control plane, point database_url
# at the restored database (or rename databases), and start it again.
#
#   .\Restore-Database.ps1 -Dump <file.dump> -TargetDatabase sismulnet_restored [-ApplicationConfig <json with a role allowed to CREATE DATABASE>]
param(
 [Parameter(Mandatory)][string]$Dump,
 [Parameter(Mandatory)][ValidatePattern('^[a-z_][a-z0-9_]{0,62}$')][string]$TargetDatabase,
 [string]$ApplicationConfig = (Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'),
 [string]$PgBin = (Join-Path $env:ProgramFiles 'PostgreSQL/17/bin')
)
$ErrorActionPreference = 'Stop'
if (!(Test-Path -LiteralPath $Dump)) { throw 'Dump file not found' }
$uri = [Uri](Get-Content -LiteralPath $ApplicationConfig -Raw | ConvertFrom-Json).database_url
$credentials = $uri.UserInfo.Split(':', 2)
if ($credentials.Count -ne 2) { throw 'database_url must include a user and password' }
$port = if ($uri.Port -gt 0) { $uri.Port } else { 5432 }
$common = @('--host', $uri.Host, '--port', $port, '--username', [Uri]::UnescapeDataString($credentials[0]), '--no-password')
$saved = $env:PGPASSWORD
try {
 $env:PGPASSWORD = [Uri]::UnescapeDataString($credentials[1])
 $exists = & (Join-Path $PgBin 'psql.exe') @common -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$TargetDatabase'"
 if ($LASTEXITCODE -ne 0) { throw 'Cannot connect to PostgreSQL' }
 if ($exists -eq '1') { throw "Database $TargetDatabase already exists; choose a new name (this script never overwrites)" }
 & (Join-Path $PgBin 'createdb.exe') @common $TargetDatabase
 if ($LASTEXITCODE -ne 0) { throw 'createdb failed (the role needs CREATEDB)' }
 & (Join-Path $PgBin 'pg_restore.exe') @common --no-owner --exit-on-error -d $TargetDatabase $Dump
 if ($LASTEXITCODE -ne 0) { throw "pg_restore failed; inspect or drop $TargetDatabase manually" }
 & (Join-Path $PgBin 'psql.exe') @common -d $TargetDatabase -c @"
SELECT (SELECT max(version) FROM schema_migrations) AS schema_version,
       (SELECT count(*) FROM users) AS users, (SELECT count(*) FROM devices) AS devices,
       (SELECT count(*) FROM peers) AS peers, (SELECT count(*) FROM audit_log) AS audit_events
"@
} finally { $env:PGPASSWORD = $saved }
Write-Host "Restored into $TargetDatabase. The live database was not modified."
