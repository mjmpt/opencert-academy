# Go-live runbook (VM)

Written 2026-11-23. Takes OpenCert Academy from a blank VM to a private preview, then to public once `docs/security/launch-checklist.md` passes. Nothing here has been run on a real VM yet.

## What only the operator can do (blocks the steps below)
| Item | Needed for |
|---|---|
| Register opencertacademy.com (and .org) and add the zone to a Cloudflare account | steps 3 and 4 |
| Choose the VM provider and region (2 vCPU, 2 to 4 GB RAM, Debian 13 or Ubuntu 24.04 LTS) | step 1 |
| Email relay account (Amazon SES first choice) with the domain verified | step 7 |
| S3-compatible bucket for backups: server-side encryption on, lifecycle rule deleting objects after 35 days | step 6 |
| Operator legal name, postal address and governing law in Terms and Privacy Notice; lawyer review | before public launch |
| Git repository (CI runs `app/scan.sh`; secret scanning, checklist S8 and A9) | before public launch |

## 1. VM
Create the VM, add your SSH public key for a sudo user (not root). If possible, join it to Tailscale or WireGuard and use that range as `--admin-cidr` (checklist S2).

## 2. Harden
```
scp -r app/deploy/harden <admin>@<vm>:~/
ssh <admin>@<vm> 'sudo sh ~/harden/harden.sh --admin-user <admin> --admin-cidr <your-ip>/32'
```
Keep the first SSH session open until a second login works.

## 3. Cloudflare and DNS
- `A` record for `opencertacademy.com` and `www` to the VM IP, proxied (orange cloud).
- SSL/TLS mode **Full (strict)**, "Always Use HTTPS" on, minimum TLS 1.2. HSTS comes from the app (`OCA_SECURE=1`).
- The VM firewall admits 80/443 only from Cloudflare ranges (refreshed daily by the timer from step 2).

## 4. Origin certificate
Cloudflare dashboard, SSL/TLS, Origin Server, Create certificate (RSA or ECC, hostnames `opencertacademy.com` and `*.opencertacademy.com`). On the VM:
```
sudo apt-get install -y caddy
sudo install -m 0640 -g caddy cf-origin.pem /etc/caddy/cf-origin.pem
sudo install -m 0640 -g caddy cf-origin.key /etc/caddy/cf-origin.key
```
Keep a copy of the key in the password manager (needed by the restore runbook).

## 5. Install the app
On this PC (WSL):
```
sh app/deploy/package.sh
```
It runs vet and the content rules, builds `app/dist/oca-<stamp>.tar.gz` and its `.sha256`. Copy both and `app/deploy/install.sh` to the VM, then:
```
sudo sh install.sh oca-<stamp>.tar.gz
```
The first run creates `/etc/oca/oca.env` with a new `OCA_SECRET` and stops. Edit it: `OCA_BASE_URL`, `OCA_ALLOWLIST` (invited addresses), `OCA_ADMINS`, the SMTP settings. Keep `OCA_PRIVATE=1` and `OCA_ALLOW_DRAFTS=1` for the private preview (all content is still `ai-draft`). Run `install.sh` again: it installs the unit and Caddy, switches `/opt/oca/current`, waits for `/healthz` and rolls back by itself if the new release does not answer.

## 6. Backups (Litestream)
Download the amd64 `.deb` from the Litestream GitHub releases page, check its checksum, `sudo apt-get install ./litestream-*.deb`. Write `/etc/oca/litestream.env` (mode 0600, root) with `LITESTREAM_ACCESS_KEY_ID`, `LITESTREAM_SECRET_ACCESS_KEY`, `LITESTREAM_BUCKET`, `LITESTREAM_ENDPOINT`, `LITESTREAM_REGION`, then run `install.sh` again (it installs `/etc/litestream.yml` and starts the service). Use a key that can only reach that bucket (checklist D4).

## 7. Email
Put the SES SMTP user and password in `/etc/oca/oca.env`. In Cloudflare DNS (grey cloud): the SES DKIM CNAMEs, an SPF `TXT` that includes SES, and `_dmarc` with `p=quarantine` (checklist E1). Test: request a password reset code for an allowlisted address and check the headers show SPF, DKIM and DMARC pass.

## 8. Admin account
Sign up with an address that is in both `OCA_ALLOWLIST` and `OCA_ADMINS`, confirm it, turn on two-step sign-in. `/en/admin/reports/` must open.

## 9. Evidence and checks
- `sudo sh ~/harden/verify.sh ~/evidence` and copy the folder to `docs/security/evidence/<date>/`.
- OWASP ZAP baseline scan, Mozilla Observatory, SSL Labs (V1, V2).
- An uptime monitor on `https://opencertacademy.com/healthz` that alerts the operator (V3).
- A timed restore to a second VM with `docs/security/restore-runbook.md` (D2).
- Fill in `docs/security/launch-checklist.md` with dates and evidence.

## 10. Public launch
Only when every checklist line is PASS: set `OCA_PRIVATE=0` in `/etc/oca/oca.env`, `sudo systemctl restart oca`.

## Updates and rollback
Every update is `package.sh` on the PC, then `install.sh` on the VM (keeps the last 3 releases). Manual rollback:
```
sudo ln -sfn /opt/oca/releases/<previous> /opt/oca/current && sudo systemctl restart oca
```
