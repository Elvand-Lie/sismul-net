# Stage 3 rollback

Preflight on 2026-11-17 found ssh.service, ssh.socket and sshd.service not installed,
inactive and without reverse dependents. No sshd process or TCP 22/2222 listener existed.
There were no /etc/systemd/system/ssh* overrides. The recorded original states are in
tmp/stage3/preflight.json. Do not apply these instructions to another host without
checking its own original state.

If Stage 3 must be withdrawn, use the existing WSL console. These commands stop only
the monitoring SSH listener; they do not stop or reconfigure WireGuard:

```powershell
wsl -d Ubuntu -u root -- systemctl disable --now sismulnet-sshd.service
```

The default SSH masks intentionally remain after installation. To remove this
installation's masks and restore their original unmasked state, first confirm the two
/etc/systemd/system/ssh.service and ssh.socket symlinks still point to /dev/null and
no other application has adopted SSH. Unmasking does not start a unit. Immediately
disable the newly installed defaults in the same console; do not enable/start them:

```bash
sudo systemctl unmask ssh.service ssh.socket
sudo systemctl disable --now ssh.service ssh.socket
sudo systemctl daemon-reload
sudo systemctl is-active ssh.service ssh.socket
sudo ss -lntp
```

Expected: both default units disabled/inactive and no TCP SSH listener. If any original
state or symlink differs from the recorded preflight, stop for review. No firewall change
is required for rollback.

Unmasking does not remove the installed packages or restore the original not-installed
package state. A later package reinstall/upgrade might start the ordinary SSH units;
retaining the masks is safer until removal or general SSH use is separately reviewed.
Package/account/host-key removal is a separate reviewed cleanup, not automatic rollback.
Preserve the monitoring identity and host key unless their removal is explicitly wanted.

Stop the local Go process or remove its SISMULNET_SSH_TARGET / SISMULNET_SSH_CONFIG
settings to show unconfigured status. Keep all Stage 1 services, configuration, Windows
routes and its verification evidence untouched. Rollback changes still require owner
instruction; these commands have not been executed as part of installation.
