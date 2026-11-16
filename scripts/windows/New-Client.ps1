param(
 [Parameter(Mandatory)][string]$Endpoint,
 [Parameter(Mandatory)][string]$ServerPublicKey,
 [string]$Address = '10.8.1.2',
 [switch]$FullTunnel,
 [string]$OutputDirectory = (Join-Path $env:LOCALAPPDATA 'SismulNet/clients/sismul-local')
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$output = [IO.Path]::GetFullPath($OutputDirectory)
if (Test-Path -LiteralPath $output) { throw 'Use a new output directory to avoid overwriting existing keys.' }
New-Item -ItemType Directory -Path $output | Out-Null
try {
 $sid = [Security.Principal.WindowsIdentity]::GetCurrent().User
 $acl = New-Object Security.AccessControl.DirectorySecurity
 $acl.SetOwner($sid)
 $acl.SetAccessRuleProtection($true, $false)
 $rule = New-Object Security.AccessControl.FileSystemAccessRule($sid, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow')
 $acl.AddAccessRule($rule)
 # The approved tunnel service runs as LocalSystem and must read this configuration.
 $systemSid = New-Object Security.Principal.SecurityIdentifier('S-1-5-18')
 $systemRule = New-Object Security.AccessControl.FileSystemAccessRule($systemSid, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow')
 $acl.AddAccessRule($systemRule)
 Set-Acl -LiteralPath $output -AclObject $acl
 Push-Location $root
 try {
  $argsList = @('run', './cmd/wg-client', '-json', '-endpoint', $Endpoint, '-server-key', $ServerPublicKey, '-address', $Address)
  if ($FullTunnel) { $argsList += '-full' }
  # Capture secret output in memory; do not print or transcribe it.
  $config = & go @argsList
  if ($LASTEXITCODE -ne 0) { throw 'Client generation failed' }
  $result = ($config -join "`n") | ConvertFrom-Json
  Write-Host "Client PUBLIC key: $($result.public_key)"
  $path = Join-Path $output 'sismul-local.conf'
  [IO.File]::WriteAllText($path, $result.config, [Text.UTF8Encoding]::new($false))
  Write-Host "Config saved with restricted ACL: $path"
 } finally { Pop-Location }
} catch { throw }
