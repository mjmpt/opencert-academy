# Security launch checklist

OpenCert Academy does not go public, and no major release ships, until every line below is marked PASS with a date and the evidence (command output, scan report or screenshot) saved under `docs/security/evidence/`.

Baselines: CIS Debian/Ubuntu Level 1 for the server, OWASP ASVS 4.0 Level 2 for the application.

| # | Area | Check | Result | Date | Evidence |
|---|---|---|---|---|---|
| S1 | Server | SSH accepts keys only, password auth off, root login off | | | |
| S2 | Server | SSH reachable only from admin IPs or over Tailscale/WireGuard | | | |
| S3 | Server | nftables: inbound 80/443 only, and only from Cloudflare ranges | | | |
| S4 | Server | unattended-upgrades enabled for security updates | | | |
| S5 | Server | fail2ban or CrowdSec active | | | |
| S6 | Server | auditd running, time sync running | | | |
| S7 | Server | App runs as unprivileged user with systemd sandboxing (ProtectSystem=strict, NoNewPrivileges, PrivateTmp, SystemCallFilter) | | | |
| S8 | Server | Secrets in root-only env file or sops, none in git (secret scan clean) | | | |
| S9 | Server | CIS Level 1 scan (Lynis or OpenSCAP) reviewed, findings fixed or accepted in writing | | | |
| A1 | App | Security headers: CSP (no unsafe-inline), HSTS preload, X-Content-Type-Options, Referrer-Policy, Permissions-Policy | | | |
| A2 | App | All SQL parameterized, templates auto-escape | | | |
| A3 | App | CSRF tokens on every state-changing request | | | |
| A4 | App | Authorization test for every route (user A cannot read or change user B) | | | |
| A5 | App | Passwords: argon2id, HIBP range check, no length cap below 64 | | | |
| A6 | App | Session cookies Secure, HttpOnly, SameSite; rotate on login; revoke on password change | | | |
| A7 | App | Rate limits and lockout on sign-in, sign-up, reset, email send | | | |
| A8 | App | Passkeys, TOTP and OAuth flows tested, including account linking edge cases | | | |
| A9 | App | govulncheck, gosec and dependency scan clean in CI | | | |
| A10 | App | Question bank scraping limits and per-session signed question sets work | | | |
| E1 | Email | SPF, DKIM, DMARC (p=quarantine or stricter) published and passing | | | |
| E2 | Email | Bounce and complaint webhook suppresses addresses | | | |
| E3 | Email | Reset and verification links expire, are single-use and tied to the account | | | |
| D1 | Data | Litestream backup running, encrypted at rest at the provider | | | |
| D2 | Data | Full restore to a fresh VM done and timed (target under 30 minutes) | | | |
| D3 | Data | Logs contain no passwords, tokens or full IP addresses | | | |
| D4 | Data | API keys (SES, storage) are least-privilege and rotated | | | |
| D5 | Data | Data export and account deletion work end to end | | | |
| V1 | Verify | OWASP ZAP baseline scan, no high findings | | | |
| V2 | Verify | Mozilla Observatory A or better, SSL Labs A+ | | | |
| V3 | Verify | Uptime and error alerts reach the operator | | | |
| V4 | Verify | Incident response and breach notification procedure written | | | |
| V5 | Verify | Independent penetration test of auth (and payments, before premium opens) | | | |
| L1 | Legal | Terms of service, privacy policy, DMCA contact, vendor disclaimer footer live | | | |

## Browser edition (GitHub Pages)

The table above is the gate for the hosted edition (own VM, accounts, email). It stays open until that edition goes live.

The browser edition has no server, no accounts, no database and no email: it is a set of static files served by GitHub Pages, and progress stays in the visitor's browser. Items S1 to S9, A2 to A8, A10, E1 to E3, D1, D2, D4, D5, V3 and V5 have nothing to apply to. Its own gate:

| # | Check | Result | Date | Evidence |
|---|---|---|---|---|
| B1 | Meta CSP on every static page, no unsafe-inline, nothing loaded from other domains (`StaticCSP` in `app/internal/web/static.go`) | PASS | 2026-12-05 | `TestStaticPages`; `evidence/2026-12-05-browser-edition.md` |
| B2 | No analytics, ads, cookies or third-party scripts | PASS | 2026-12-05 | Privacy Notice section 6; static build grep in the evidence file |
| B3 | Templates auto-escape; lesson Markdown drops raw HTML (same code as A2) | PASS | 2026-12-05 | `go test ./...` in CI |
| B4 | govulncheck, gosec and tests clean; CI and Pages Actions pinned by commit SHA (A9) | PASS | 2026-12-05 | `app/scan.sh` on 2026-12-05, `.github/workflows/*.yml` |
| B5 | No secrets in the repository; GitHub secret scanning and push protection on, 0 alerts (S8) | PASS | 2026-12-05 | GitHub API, evidence file |
| B6 | HTTPS enforced by GitHub Pages | PASS | 2026-12-05 | GitHub API `https_enforced: true` |
| B7 | Private vulnerability reporting on; `SECURITY.md` explains how to report | PASS | 2026-12-05 | GitHub API, `SECURITY.md` |
| B8 | Browser-edition Terms of Use and Privacy Notice in 16 languages, vendor disclaimer footer on every page (L1); lawyer review done | PASS | 2026-12-05 | `legal/<lang>/terms-browser.md`, `privacy-browser.md` |
| B9 | Site built in CI with 0 missing internal links | PASS | 2026-12-05 | `pages` workflow run |
| B10 | `security.txt` (RFC 9116) published at `/.well-known/security.txt`, naming the private vulnerability reporting page | PASS | 2026-12-12 | `TestStaticExport`; `evidence/2026-12-12-hardening.md` |

The original browser release used manual deployment. Pages now builds on changes to site inputs on main and on manual runs. Both paths require the build and CI checks to pass before deployment. See [the December 17 review](evidence/2026-12-17-browser-audit.md).

GitHub Pages cannot send HTTP headers (HSTS, X-Frame-Options), so V2 does not apply in full; the meta CSP covers scripts, styles and connections.

## Implementation status (not a PASS)

Code for these items exists in `app/` as of 2026-11-21. None is marked PASS: evidence has to come from the production VM and be saved here.

Update 2026-11-21 (later): every test now runs and passes on Linux (WSL Ubuntu 26.04, Go 1.27.4), and the browser check found and fixed one security-relevant bug: verify and reset pages sent `Referrer-Policy: no-referrer`, which makes browsers post with `Origin: null`, so the Origin check refused every email confirmation. A regression test covers it. `app/scan.sh` runs gofmt, vet, tests, lint, content rules, govulncheck and gosec; all clean. `.github/workflows/ci.yml` runs the same script.

Update 2026-12-12: security scan and hardening pass (`evidence/2026-12-12-hardening.md`). Mail header validation now covers the outbox sender as well as SMTP; reset codes use rejection sampling; the hosted env example defaults drafts off; `serve` warns when `OCA_SECURE` or `OCA_SECRET` is missing; language and theme cookies take the `__Host-` prefix in secure mode; `clientIP` only accepts parseable proxy IPs; `localPath` rejects percent-encoded host-relative forms; the database files are pinned to 0600 at open. Browser gate row B10 added for `security.txt`. Hosted items stay code-only (no VM evidence yet).

- A1: headers middleware in `internal/web/server.go` (CSP has no unsafe-inline; HSTS only with `OCA_SECURE=1`).
- A2: all SQL in `internal/store` uses placeholders; templates use `html/template`; lesson Markdown drops raw HTML.
- A3: HMAC-bound CSRF token on every POST plus an Origin check.
- A4: attempts, sessions and exports are always looked up with the signed-in user's ID; `web_test.go` checks that user B gets 404 on user A's attempt.
- A5: argon2id (m=19 MiB, t=2, p=1), HIBP range check, length 12 to 256 bytes with a letter, a digit and a symbol (rules since 2026-11-23, checked on the server and shown live in the form).
- Update 2026-11-23: install and update path for the VM: `app/deploy/package.sh` builds a checksummed release bundle, `app/deploy/install.sh` installs it with a health check and automatic rollback; full runbook in `docs/go-live.md`. Not run on a VM yet.
- A6: random session IDs stored as SHA-256 hashes; HttpOnly, SameSite=Lax, `__Host-` and Secure in production; new ID at login; all sessions end on password change or reset.
- A7: per-IP and per-account limits on sign-in, sign-up, reset, resend and simulation starts; lockout from the fifth failed sign-in.
- A8 (part): TOTP two-step sign-in with 10 single-use recovery codes. Secrets sealed with AES-256-GCM (key derived from the server secret, bound to the user ID). Codes accepted once per 30-second step (no replay), one step of drift either side. Wrong codes count towards the sign-in lockout. Setup needs the current password; turning it off needs the password and a code. Enabling it signs out other devices. Mail notice on enable, disable and recovery-code use. Admin pages require it. Tested end to end in `web/mfa_test.go`, RFC 6238 vectors in `auth/totp_test.go`. Passkeys and OAuth not built.
- A9 (part): govulncheck 1.10.0 clean; gosec 2.30.0 clean with G104 and G304 excluded (reasons in `app/scan.sh`) and the other reviewed findings marked `#nosec` with a reason. Fixed from gosec: question selection now seeded from crypto/rand; stored argon2 parameters are bounded; a failed lockout-counter write now refuses the sign-in; logout fails closed if the session cannot be deleted. CI workflow written but not running yet (no repository). Actions still to pin by commit SHA.
- Argon2id runs are capped at `GOMAXPROCS` (at least 2) at once, so a burst of sign-ins cannot exhaust RAM (see `docs/load-test.md`).
- A10: question sets signed per attempt, answers never sent to the browser before submit, 20 simulations per user per day. Watermarking not built.
- E3: verification (24 h) and reset (1 h) tokens are single-use, stored hashed, tied to the user, consumed only by POST.
- D3: request log keeps method, path without query, status and duration; token paths are masked; no IPs. Caddyfile drops IPs and cookies from its log.
- D5: JSON export and immediate deletion on the account page.
- S7: `app/deploy/oca.service` has the sandboxing options.
- L1: draft terms, privacy and about pages in three languages; disclaimer footer on every page. Needs legal review and a DMCA contact.
- Update 2026-11-22: server hardening kit in `app/deploy/harden/` (`harden.sh` installs and configures; `verify.sh` collects evidence per item). S1: `sshd-oca.conf` (keys only, no root, AllowUsers, refuses to run if the admin has no key). S2/S3: `nftables.conf` default drop, SSH only from `--admin-cidr`, 80/443 only from Cloudflare sets refreshed daily by `update-cloudflare-ips.sh` (keeps old sets if a download looks wrong). S4: `20auto-upgrades`. S5: fail2ban `jail-oca.local`. S6: `audit-oca.rules`, chrony. S9: `sysctl-oca.conf` CIS network and kernel settings, Lynis installed and run by `verify.sh`. D1: `app/deploy/litestream.yml`. D2: `docs/security/restore-runbook.md`. V4: `docs/security/incident-response.md` (GDPR 72 h, LGPD notification). Checked on this PC: shell syntax of all scripts and `nft -c` on the ruleset; nothing applied to a real VM yet, so none of these is PASS.
- Full `app/scan.sh` clean on 2026-11-22 (gofmt, vet, all tests, lint, content rules with 235 lessons and 671 questions, govulncheck, gosec).
- Not started: A8 passkeys and OAuth, E1, E2, D4, V1 to V3, V5, S8 secret scanning in CI (needs the git repository).
