# Creates a separate peer-management identity only after the live-change review.
param([switch]$Apply)
$ErrorActionPreference = 'Stop'
if (!$Apply) { throw 'Review docs/DEVICE_MANAGEMENT_REVIEW.md before running with -Apply.' }
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$directory = Join-Path $env:LOCALAPPDATA 'SismulNet/management-ssh'
$sid = [Security.Principal.WindowsIdentity]::GetCurrent().User
if (!(Test-Path -LiteralPath $directory)) {
 New-Item -ItemType Directory -Path $directory | Out-Null
 $acl = New-Object Security.AccessControl.DirectorySecurity
 $acl.SetOwner($sid); $acl.SetAccessRuleProtection($true, $false)
 $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($sid, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow'))
 Set-Acl -LiteralPath $directory -AclObject $acl
} else {
 $acl = Get-Acl -LiteralPath $directory
 $rules = @($acl.GetAccessRules($true, $true, [Security.Principal.SecurityIdentifier]))
 if (!$acl.AreAccessRulesProtected -or $rules.Count -ne 1 -or $rules[0].IdentityReference.Value -ne $sid.Value -or $rules[0].AccessControlType -ne 'Allow' -or $rules[0].FileSystemRights -ne 'FullControl') { throw 'Existing management directory permissions require review' }
}
$keyPath = Join-Path $directory 'manage_ed25519'
if (!(Test-Path -LiteralPath $keyPath)) {
 if (Test-Path -LiteralPath "$keyPath.pub") { throw 'Public key exists without its private key' }
 $process = Start-Process ssh-keygen.exe -ArgumentList @('-q','-t','ed25519','-N','""','-C','sismulnet-manage','-f',('"'+$keyPath+'"')) -WindowStyle Hidden -Wait -PassThru
 if ($process.ExitCode -ne 0) { throw 'Management key generation failed' }
}
if (!(Test-Path -LiteralPath "$keyPath.pub")) { throw 'Existing public key missing; private key preserved' }
$publicLinux = (& wsl -d Ubuntu --exec wslpath -a -u "$keyPath.pub" | Out-String).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve public key path' }
$installer = (& wsl -d Ubuntu --exec wslpath -a -u (Join-Path $root 'scripts/ubuntu/install-management.sh') | Out-String).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve installer path' }
& wsl -d Ubuntu -u root --exec bash $installer --apply $publicLinux
if ($LASTEXITCODE -ne 0) { throw 'Management installation failed; do not broaden permissions' }
$hostKey = ((& wsl -d Ubuntu -u root --exec cat /etc/ssh/ssh_host_ed25519_key.pub | Out-String).Trim() -split '\s+')
if ($LASTEXITCODE -ne 0 -or $hostKey.Count -lt 2 -or $hostKey[0] -ne 'ssh-ed25519') { throw 'Cannot read public SSH host key' }
$knownHosts = Join-Path $directory 'known_hosts'
$pin = "[10.8.1.1]:2223 $($hostKey[0]) $($hostKey[1])"
if ((Test-Path -LiteralPath $knownHosts) -and [IO.File]::ReadAllText($knownHosts).Trim() -ne $pin) { throw 'Pinned management host key differs; review before replacing trust' }
[IO.File]::WriteAllText($knownHosts,($pin+"`n"),[Text.UTF8Encoding]::new($false))
$configPath = Join-Path $directory 'config'
$config = @"
Host sismul-local-manage
    HostName 10.8.1.1
    Port 2223
    User sismul-manage
    IdentityFile "$($keyPath.Replace('\','/'))"
    UserKnownHostsFile "$($knownHosts.Replace('\','/'))"
    IdentitiesOnly yes
    StrictHostKeyChecking yes
    BatchMode yes
    ClearAllForwardings yes
    PermitLocalCommand no
"@
if ((Test-Path -LiteralPath $configPath) -and [IO.File]::ReadAllText($configPath) -ne $config) { throw 'Existing management SSH config differs; review before replacing' }
[IO.File]::WriteAllText($configPath,$config,[Text.UTF8Encoding]::new($false))
& ssh -F $configPath -T sismul-local-manage id
if ($LASTEXITCODE -ne 2) { throw 'Management identity must reject arbitrary commands' }
$reply = '{"operation":"invalid","public_key":"invalid","address":"10.8.1.3"}' | & ssh -F $configPath -T sismul-local-manage manage
if ($LASTEXITCODE -ne 1 -or (($reply -join "`n") | ConvertFrom-Json).error -ne 'invalid_request') { throw 'Management validation test failed' }
$applicationPath = Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'
$application = Get-Content -Raw -LiteralPath $applicationPath | ConvertFrom-Json
$application.nodes[0].management_target = 'sismul-local-manage'
$application.nodes[0].management_config = $configPath
[IO.File]::WriteAllText($applicationPath,($application | ConvertTo-Json -Depth 10),[Text.UTF8Encoding]::new($false))
Write-Host 'Management identity configured. Restart the device application to enable its reconciler.'
