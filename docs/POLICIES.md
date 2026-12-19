# Account and data policies

Decisions the proposal left open, and how the prototype implements each one.

## Registration: accounts are created by an admin

There is no public sign-up page. An admin creates every account on **Admin → Pengguna**
(email, display name, role, initial password), and the login page says so ("Akun dibuat
oleh admin."). The first admin is created from the terminal with `-create-admin EMAIL`,
or from the environment on a hosted deployment.

Why: each account can claim a WireGuard address in every region and, with full tunnel,
send internet traffic out through the node's public IP. Open registration would let
anyone use the course's VPS nodes as a free VPN exit. Closed registration also means
the prototype needs no email verification, CAPTCHA or abuse handling.

## Forgotten password: reset by an admin

The app sends no email, so there is no self-service "forgot password" link. A user who
forgets their password asks an admin. The admin runs, on the control-plane host:

```
sismulnet -config <application.json> -reset-password user@example.com
```

The new password is read from stdin without echo. A reset ends all of that user's
sessions. The user then signs in and changes the password on **Akun → Ubah kata sandi**,
which also ends their other sessions. Passwords are stored as bcrypt hashes and are never
shown or logged.

Logins are rate-limited per source address and per address plus email (5 failures per
15 minutes per account, 20 per address). Behind the Codespaces forwarder every visitor
shares one source address, so 20 failed logins by anyone block all logins for 15
minutes; this trade-off is explained in [CODESPACE.md](CODESPACE.md).

## Deactivating an account

**Admin → Pengguna → Nonaktifkan** ends the user's sessions at once and revokes all of
their devices; the reconcilers remove the peers from the nodes. Reactivating restores
login but not the old devices: the user creates new ones.

## Data retention

| Data | Kept | Why |
|---|---|---|
| Accounts | Until an admin deactivates them; rows are never deleted. | Devices and audit entries refer to them. |
| Sessions | 12 hours; expired rows are removed at the next login. Logout deletes the session. | |
| Device private keys and client configs | **Never stored.** Shown once on creation or regeneration, then discarded. | A database leak must not give tunnel access. |
| Devices, including revoked ones | Kept with their public key, address, timestamps and last transfer counters. | History and the transfer chart. A revoked device's address returns to the pool once its peer is removed from the node. |
| Audit log | Kept indefinitely. | Accountability for logins, device changes, account changes and node actions. |
| Backups | Daily `pg_dump` on a Linux control plane; dumps older than 14 days are deleted (`deploy/control-plane/sismulnet-backup.service`). | |

For the course demonstration the data is discarded with the environment: the codespace
and its PostgreSQL are deleted after the demo. A long-running deployment would add a
scheduled job to prune revoked devices and audit entries older than an agreed period
(for example one semester); that job is not part of the prototype.
