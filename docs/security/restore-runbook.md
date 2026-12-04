# Restore runbook

Launch checklist item D2: a full restore to a fresh VM, done and timed before launch (target under 30 minutes). Written 2026-11-22; not yet exercised.

## Before you start

- Access to the backup bucket credentials (`/etc/oca/litestream.env` contents, kept in the password manager).
- The repository at the release tag that was running.
- A copy of `/etc/oca/oca.env` from the password manager (never from git).

## Steps (start a timer)

1. Create a VM (same size and OS as production) and add your SSH key for the admin user.
2. Copy `app/deploy/harden/` to the VM and run `sudo sh harden.sh --admin-user <name> --admin-cidr <your-ip>/32`.
3. Install Litestream from its release package and copy `app/deploy/litestream.yml` to `/etc/litestream.yml`; put credentials in `/etc/oca/litestream.env`.
4. Restore the database:
   ```
   sudo -u oca litestream restore -config /etc/litestream.yml -o /var/lib/oca/oca.db /var/lib/oca/oca.db
   ```
5. Install the app: put the saved `/etc/oca/oca.env` (mode 0600, root) and `/etc/oca/litestream.env` back, copy the latest release bundle and its `.sha256`, then `sh install.sh <bundle.tar.gz>` (it installs the unit and Caddy, switches `/opt/oca/current` and starts the services; see `docs/go-live.md`).
6. Put the Cloudflare Origin certificate back in `/etc/caddy/cf-origin.pem` and `.key` (mode 0640, group caddy) before step 5, or `caddy validate` fails.
7. Point Cloudflare DNS to the new VM (or test with a hosts-file entry first).
8. Check: sign in with a test account, open a course, start and submit a simulation, confirm progress from before the incident is present.
9. Stop the timer and record the time, the backup point restored and any problems in `docs/security/evidence/<date>/restore.md`.

## Integrity check

`sqlite3 /var/lib/oca/oca.db "PRAGMA integrity_check;"` must print `ok` before the app starts.
