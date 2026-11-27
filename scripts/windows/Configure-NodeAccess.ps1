# Sets up (or re-verifies) the Windows control plane's access to the WSL node:
# two SSH identities (status-only and peer-management), node provisioning through
# scripts/node/provision-node.sh, pinned host keys, and the SSH configs referenced by
# application.json. Every step is idempotent and refuses to replace existing keys,
# trust pins or configs that differ; rerunning it on a configured system changes nothing.
param(
 [switch]$Apply,
 [string]$NodeEnv = (Join-Path $PSScriptRoot '../../deploy/nodes/local-wsl.env'),
 [string]$Distribution = 'Ubuntu'
)
$ErrorActionPreference = 'Stop'
if (!$Apply) { throw 'Review scripts/node/provision-node.sh and docs/DEPLOYMENT.md, then run with -Apply.' }
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$sid = [Security.Principal.WindowsIdentity]::GetCurrent().User

# A directory readable only by the current user (private SSH keys live here).
function New-PrivateDirectory([string]$Path) {
 if (!(Test-Path -LiteralPath $Path)) {
  New-Item -ItemType Directory -Path $Path | Out-Null
  $acl = New-Object Security.AccessControl.DirectorySecurity
  $acl.SetOwner($sid); $acl.SetAccessRuleProtection($true, $false)
  $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($sid, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow'))
  Set-Acl -LiteralPath $Path -AclObject $acl
  return
 }
 $acl = Get-Acl -LiteralPath $Path
 $rules = @($acl.GetAccessRules($true, $true, [Security.Principal.SecurityIdentifier]))
 if (!$acl.AreAccessRulesProtected -or $rules.Count -ne 1 -or $rules[0].IdentityReference.Value -ne $sid.Value -or $rules[0].FileSystemRights -ne 'FullControl') {
  throw "Permissions on $Path require review; nothing was replaced"
 }
}

function New-Identity([string]$Directory, [string]$Name) {
 New-PrivateDirectory $Directory
 $key = Join-Path $Directory $Name
 if (!(Test-Path -LiteralPath $key)) {
  if (Test-Path -LiteralPath "$key.pub") { throw "$key.pub exists without its private key" }
  $p = Start-Process ssh-keygen.exe -ArgumentList @('-q','-t','ed25519','-N','""','-C',"sismulnet-$Name",'-f',('"'+$key+'"')) -WindowStyle Hidden -Wait -PassThru
  if ($p.ExitCode -ne 0) { throw "Key generation failed for $Name" }
 }
 if (!(Test-Path -LiteralPath "$key.pub")) { throw "$key.pub is missing; private key preserved" }
 return $key
}

function ConvertTo-WslPath([string]$Path) {
 $converted = (& wsl -d $Distribution --exec wslpath -a -u $Path | Out-String).Trim()
 if ($LASTEXITCODE -ne 0) { throw "Cannot resolve $Path in WSL" }
 return $converted
}

# Writes a file only if it is new or identical, so trust is never silently replaced.
function Set-ReviewedFile([string]$Path, [string]$Content) {
 if ((Test-Path -LiteralPath $Path) -and [IO.File]::ReadAllText($Path) -ne $Content) { throw "$Path differs; review before replacing" }
 [IO.File]::WriteAllText($Path, $Content, [Text.UTF8Encoding]::new($false))
}

$statusDir = Join-Path $env:LOCALAPPDATA 'SismulNet/ssh'
$manageDir = Join-Path $env:LOCALAPPDATA 'SismulNet/management-ssh'
$statusKey = New-Identity $statusDir 'status_ed25519'
$manageKey = New-Identity $manageDir 'manage_ed25519'

# The helper is a Linux binary built from this repository.
Push-Location $root
try {
 $env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
 & go build -trimpath -o scripts/node/sismulnet-peerctl ./cmd/wg-peerctl
 if ($LASTEXITCODE -ne 0) { throw 'Helper build failed' }
} finally { Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue; Pop-Location }

$provision = ConvertTo-WslPath (Join-Path $root 'scripts/node/provision-node.sh')
$envFile = ConvertTo-WslPath (Resolve-Path $NodeEnv).Path
$statusPub = ConvertTo-WslPath "$statusKey.pub"
$managePub = ConvertTo-WslPath "$manageKey.pub"
& wsl -d $Distribution -u root --exec env "STATUS_KEY_FILE=$statusPub" "MANAGE_KEY_FILE=$managePub" bash $provision --apply $envFile
if ($LASTEXITCODE -ne 0) { throw 'Node provisioning failed; inspect its output' }

# Pin the host key read through the local WSL console (trusted path), not ssh-keyscan.
$hostKey = ((& wsl -d $Distribution -u root --exec cat /etc/ssh/ssh_host_ed25519_key.pub | Out-String).Trim() -split '\s+')
if ($LASTEXITCODE -ne 0 -or $hostKey[0] -ne 'ssh-ed25519') { throw 'Cannot read the node SSH host key' }
$gateway = ((Get-Content -LiteralPath $NodeEnv | Where-Object { $_ -like 'NODE_SUBNET=*' }) -replace '^NODE_SUBNET=(\d+\.\d+\.\d+)\.0/24$', '$1.1')
foreach ($identity in @(@{Dir=$statusDir; Key=$statusKey; Alias='sismul-local-status'; Port=2222; User='sismul-status'},
                        @{Dir=$manageDir; Key=$manageKey; Alias='sismul-local-manage'; Port=2223; User='sismul-manage'})) {
 $knownHosts = Join-Path $identity.Dir 'known_hosts'
 Set-ReviewedFile $knownHosts ("[$gateway]:$($identity.Port) $($hostKey[0]) $($hostKey[1])`n")
 Set-ReviewedFile (Join-Path $identity.Dir 'config') @"
Host $($identity.Alias)
    HostName $gateway
    Port $($identity.Port)
    User $($identity.User)
    IdentityFile "$($identity.Key.Replace('\','/'))"
    UserKnownHostsFile "$($knownHosts.Replace('\','/'))"
    IdentitiesOnly yes
    StrictHostKeyChecking yes
    BatchMode yes
    ClearAllForwardings yes
    PermitLocalCommand no
"@
}

# Each identity can run exactly its one command.
$statusConfig = Join-Path $statusDir 'config'; $manageConfig = Join-Path $manageDir 'config'
& ssh -F $statusConfig -T sismul-local-status status | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Status identity failed' }
& ssh -F $statusConfig -T sismul-local-status id 2>$null
if ($LASTEXITCODE -ne 2) { throw 'Status identity must reject other commands' }
& ssh -F $manageConfig -T sismul-local-manage id 2>$null
if ($LASTEXITCODE -ne 2) { throw 'Management identity must reject other commands' }
$reply = '{"operation":"invalid","public_key":"invalid","address":""}' | & ssh -F $manageConfig -T sismul-local-manage manage
if ($LASTEXITCODE -ne 1 -or (($reply -join "`n") | ConvertFrom-Json).error -ne 'invalid_request') { throw 'Management validation probe failed' }
Write-Host "Node access verified. application.json uses status_config=$statusConfig and management_config=$manageConfig."
