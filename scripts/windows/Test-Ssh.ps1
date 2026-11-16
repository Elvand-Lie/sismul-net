param([Parameter(Mandatory)][ValidatePattern("^[a-zA-Z0-9][a-zA-Z0-9_.-]*$")][string]$Target)
$ErrorActionPreference = 'Stop'
# Host enrollment must happen separately after out-of-band fingerprint verification.
& ssh -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=5 $Target 'uname -s; id; command -v sudo; ip -4 route show default'
if ($LASTEXITCODE -ne 0) { throw 'SSH check failed. Verify alias, key authentication and pinned host key.' }
