# Stage 3: reviewed dashboard monitoring setup

Approved and applied after the requested preflight checks. Stage 1 remains intact.
[The verification report](STAGE3_VERIFICATION.md) records actual SSH restrictions and
live Go dashboard results. [Mask rollback](STAGE3_ROLLBACK.md) is documented. The
reviewed change set below is retained for reference.

## Listener and installation

Run `scripts/windows/Configure-Monitoring.ps1 -Apply` only after approval. It invokes
`scripts/ubuntu/install-monitoring-ssh.sh --apply PUBLIC_KEY_PATH` through the existing
local WSL console. No SSH administrator credentials are required or given to the app.

The Linux installer will:

1. Require the existing wg0 service and 10.8.1.1/24 address. Refuse to take over an
   existing unmanaged SSH installation or stop an existing active SSH listener.
2. Mask the default `ssh.service` and `ssh.socket` before package installation, so
   Ubuntu cannot automatically expose the normal SSH listener. The masks remain.
3. Install openssh-server without upgrades or optional recommendations. The apt dry run
   currently lists three new packages: openssh-server, openssh-sftp-server and libwrap0.
   Standard SSH host keys/configuration are created by the package and preserved on rerun.
4. Install the account/helpers below, an isolated `/etc/ssh/sshd_config_sismulnet`,
   and `/etc/systemd/system/sismulnet-sshd.service`. Validate with `sshd -t` before starting.
5. Enable/start only `sismulnet-sshd.service`: TCP **2222 on 10.8.1.1**, IPv4 only.
   It accepts only `sismul-status` from **10.8.1.2**, using public-key authentication.
   It does not listen on the WSL eth0 address, Windows LAN address, or port 22.

Review the actual files:

- [Linux installer](../../scripts/ubuntu/install-monitoring-ssh.sh)
- [Account and sudo installation](../../scripts/ubuntu/install-status.sh)
- [Complete sshd configuration](../../scripts/ubuntu/sshd_config_sismulnet)
- [Complete systemd service](../../scripts/ubuntu/sismulnet-sshd.service)
- [Windows key, pinning and test setup](../../scripts/windows/Configure-Monitoring.ps1)

## Account, command and service permissions

The new `sismul-status` account has its own primary group, no sudo/admin group membership,
and a locked password. Its shell is /bin/sh because OpenSSH needs a valid shell to run
the forced command; interactive shell access is denied by both sshd and authorized_keys.
Password/interactive authentication, root login, PTY, forwarding, tunnels, X11, user rc
and user environment settings are disabled. SFTP is not exposed despite its package dependency.

| Installed path | Owner and mode | Purpose |
| --- | --- | --- |
| /home/sismul-status and .ssh | root:root, 0755 | Account cannot edit its restrictions |
| .ssh/authorized_keys | root:root, 0644 | One public key, restrict + forced command |
| /usr/local/libexec/sismulnet-ssh | root:root, 0755 | Accepts only SSH_ORIGINAL_COMMAND=status |
| /usr/local/libexec/sismulnet-status | root:root, 0755 | Rejects arguments; runs wg-peerctl status |
| /usr/local/libexec/wg-peerctl | root:root, 0755 | Existing public-only status reader |
| /etc/sudoers.d/sismulnet-status | root:root, 0440 | Only the argument-free status wrapper |
| /etc/ssh/sshd_config_sismulnet | root:root, 0600 | Isolated listener configuration |
| /etc/systemd/system/sismulnet-sshd.service | root:root, 0644 | Runs the isolated sshd listener |

The exact sudo rule is:

```sudoers
sismul-status ALL=(root) NOPASSWD: /usr/local/libexec/sismulnet-status ""
```

The candidate rule is checked with visudo before installation. Empty quoted arguments
mean no command-line arguments are allowed. `wg-peerctl add`, arbitrary sudo, shell
commands and reading the WireGuard private configuration are not granted to the account.
The root helper runs only the fixed status operation; it never returns private keys.

The SSH daemon runs as root for authentication and drops the session to sismul-status.
Its unit makes /usr, /etc and home directories read-only and gives it a private /tmp.
NoNewPrivileges is deliberately not enabled: it would prevent the narrowly allowed
sudo status helper. The unit depends on the existing wg0 service but does not change it.

## Windows identity and host trust

Create a separate Ed25519 identity under `%LOCALAPPDATA%/SismulNet/ssh/`. It has no
passphrase because the local dashboard uses noninteractive SSH; the directory/private
directory is restricted to the current Windows user. Native OpenSSH also grants the
privileged SYSTEM/Administrators accounts access to its generated private key. This key authorizes status only, not
administration. Existing private keys are reused; a different installed public key is
rejected rather than silently rotated. All secret material stays outside the workspace.

Pin the public SSH host key by reading it through the trusted WSL console. A changed
pin is rejected. Write only dedicated `config` and `known_hosts` files in that directory;
the user's global SSH configuration/known_hosts are not edited. The config uses
StrictHostKeyChecking=yes, BatchMode=yes, IdentitiesOnly=yes and ClearAllForwardings=yes.

The setup must prove that `ssh ... status` returns public JSON and `ssh ... id` exits 2.
The Go driver uses a fixed `status` command and an eight-second deadline; it receives
no administrative shell or caller-supplied commands.

## Firewall, routing and failure behavior

**No firewall change is proposed.** Current INPUT policy is ACCEPT, and this TCP listener
is reached inside the already working WireGuard tunnel. No forwarding/NAT, Docker,
Windows Defender/Hyper-V, WSL mode, Windows route or WireGuard configuration changes
are included. If access fails, inspect the error; do not add a firewall rule automatically.

This local monitoring path depends on the VPN. If the tunnel or SSH service is down,
the dashboard reports unreachable and hides unknown metrics; it does not preserve a
previous healthy observation. A running interface is separate from recent peer activity.
Later VPS deployment can use a separately reviewed management endpoint through the
same NodeDriver, without changing the dashboard or inventing location labels.

## Validation and demo after approval

```powershell
.\scripts\windows\Configure-Monitoring.ps1 -Apply
# The setup sets these in its current PowerShell process. In a new session:
$env:SISMULNET_SSH_TARGET = 'sismul-local-status'
$env:SISMULNET_SSH_CONFIG = Join-Path $env:LOCALAPPDATA 'SismulNet/ssh/config'
go run .
Invoke-RestMethod http://127.0.0.1:8080/api/node
```

Open http://127.0.0.1:8080. Compare interface state, peer count and latest handshake
with a fresh `wg-peerctl status` observation. Test rejection of arbitrary commands and
verify sudo permissions. Compare preserved WireGuard config/key, routes and firewall
baselines. Keep the Stage 1 report unchanged and add a separate Stage 3 verification report.

## Checks already completed

Go unit tests passed for observed metrics, UTC timestamps, unavailable/malformed status,
and the existing form. A fresh actual wg-peerctl snapshot parsed successfully: interface
up, one peer, nonzero latest handshake. Go vet/build and script syntax checks are local
checks, not proof of SSH restrictions or end-to-end dashboard monitoring. Those live
checks subsequently passed as recorded in STAGE3_VERIFICATION.md. The SSH listener
and account were applied; no firewall change was needed.

The exact sudoers candidate passed visudo validation. All seven Linux helper tests
passed, including failed-read handling and the installers' apply guards. The status
reader now distinguishes a missing interface from a failed observation, rather than
reporting every read failure as an interface-down result. Unix script line endings
were normalized to LF before installation. The installed sshd configuration and effective
settings have now passed validation; the approved listener is active.

OpenSSH's [configuration manual](https://man.openbsd.org/sshd_config) documents the
forced-command/authentication restrictions; Ubuntu's [systemctl manual](https://manpages.ubuntu.com/manpages/noble/man1/systemctl.1.html)
documents masking and service management.
