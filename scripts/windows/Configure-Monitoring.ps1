# Sets up the dedicated monitoring identity and listener after Stage 3 approval.
param([switch]$Apply)
$ErrorActionPreference = 'Stop'
if (!$Apply) { throw 'Review docs/STAGE3_REVIEW.md and the scripts before running with -Apply.' }
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$directory = Join-Path $env:LOCALAPPDATA 'SismulNet/ssh'
$sid = [Security.Principal.WindowsIdentity]::GetCurrent().User
if (!(Test-Path -LiteralPath $directory)) {
 New-Item -ItemType Directory -Path $directory | Out-Null
 $acl = New-Object Security.AccessControl.DirectorySecurity
 $acl.SetOwner($sid)
 $acl.SetAccessRuleProtection($true, $false)
 $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($sid, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow'))
 Set-Acl -LiteralPath $directory -AclObject $acl
} else {
 # Preserve a valid ACL on reruns; resetting it can require extra Windows privileges.
 $acl = Get-Acl -LiteralPath $directory
 $rules = @($acl.GetAccessRules($true, $true, [Security.Principal.SecurityIdentifier]))
 if (!$acl.AreAccessRulesProtected -or $acl.GetOwner([Security.Principal.SecurityIdentifier]).Value -ne $sid.Value -or
     $rules.Count -ne 1 -or $rules[0].IdentityReference.Value -ne $sid.Value -or
     $rules[0].AccessControlType -ne 'Allow' -or $rules[0].FileSystemRights -ne 'FullControl') {
  throw 'Existing monitoring directory permissions require review; no key was replaced.'
 }
}

$keyPath = Join-Path $directory 'status_ed25519'
if (!(Test-Path -LiteralPath $keyPath)) {
 if (Test-Path -LiteralPath "$keyPath.pub") { throw 'Public key exists without its private key; inspect before continuing.' }
 # No passphrase prompt: this status-only key is protected by the Windows user ACL.
 $keygen = Start-Process -FilePath 'ssh-keygen.exe' -ArgumentList @('-q', '-t', 'ed25519', '-N', '""', '-C', 'sismulnet-status', '-f', ('"' + $keyPath + '"')) -WindowStyle Hidden -Wait -PassThru
 if ($keygen.ExitCode -ne 0) { throw 'Monitoring key generation failed' }
}
if (!(Test-Path -LiteralPath "$keyPath.pub")) { throw 'Monitoring public key is missing; existing private key was preserved.' }
& ssh-keygen -lf "$keyPath.pub"
if ($LASTEXITCODE -ne 0) { throw 'Invalid monitoring public key' }

$publicKeyLinuxPath = (& wsl -d Ubuntu --exec wslpath -a -u "$keyPath.pub" | Out-String).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve public key path in WSL' }
$installer = Join-Path $root 'scripts/ubuntu/install-monitoring-ssh.sh'
$installerLinuxPath = (& wsl -d Ubuntu --exec wslpath -a -u $installer | Out-String).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve installer path in WSL' }
& wsl -d Ubuntu -u root -- bash $installerLinuxPath --apply $publicKeyLinuxPath
if ($LASTEXITCODE -ne 0) { throw 'Monitoring SSH installation failed; tunnel configuration was not changed.' }

# Pin the public host key through the trusted local WSL console, not ssh-keyscan.
$hostKey = (& wsl -d Ubuntu -u root -- cat /etc/ssh/ssh_host_ed25519_key.pub | Out-String).Trim() -split '\s+'
if ($LASTEXITCODE -ne 0 -or $hostKey[0] -ne 'ssh-ed25519' -or $hostKey.Count -lt 2) { throw 'Cannot read SSH host public key' }
$knownHostsPath = Join-Path $directory 'known_hosts'
$pinnedKey = "[10.8.1.1]:2222 $($hostKey[0]) $($hostKey[1])"
if ((Test-Path -LiteralPath $knownHostsPath) -and [IO.File]::ReadAllText($knownHostsPath).Trim() -ne $pinnedKey) {
 throw 'Pinned SSH host key differs; review the fingerprint before replacing trust.'
}
[IO.File]::WriteAllText($knownHostsPath, ($pinnedKey + "`n"), [Text.UTF8Encoding]::new($false))
$configPath = Join-Path $directory 'config'
$config = @"
Host sismul-local-status
    HostName 10.8.1.1
    Port 2222
    User sismul-status
    IdentityFile "$($keyPath.Replace('\', '/'))"
    UserKnownHostsFile "$($knownHostsPath.Replace('\', '/'))"
    IdentitiesOnly yes
    StrictHostKeyChecking yes
    BatchMode yes
    ClearAllForwardings yes
    PermitLocalCommand no
"@
if ((Test-Path -LiteralPath $configPath) -and [IO.File]::ReadAllText($configPath) -ne $config) {
 throw 'Existing monitoring SSH config differs; inspect it before replacing.'
}
[IO.File]::WriteAllText($configPath, $config, [Text.UTF8Encoding]::new($false))
& ssh -F $configPath -T sismul-local-status status
if ($LASTEXITCODE -ne 0) { throw 'Status-only SSH test failed' }
& ssh -F $configPath -T sismul-local-status id
if ($LASTEXITCODE -ne 2) { throw 'Unexpected result: arbitrary command must be rejected with exit 2' }
$env:SISMULNET_SSH_TARGET = 'sismul-local-status'
$env:SISMULNET_SSH_CONFIG = $configPath
Write-Host 'Monitoring SSH configured. Run go run . from this PowerShell session.'
