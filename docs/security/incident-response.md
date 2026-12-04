# Incident response and breach notification procedure

Launch checklist item V4. Written 2026-11-22 as a draft for the operator to adopt; it needs a named on-call contact and legal review before launch.

## Roles

| Role | Who | Duty |
|---|---|---|
| Incident lead | The maintainer (until a team exists) | Decides severity, coordinates, approves communication |
| Technical responder | The maintainer or a named volunteer | Contains, investigates, recovers |
| Legal and privacy contact | To be named (lawyer reviewing the Privacy Notice) | Decides on regulator and user notification |

Contact addresses: security@opencertacademy.com for reports, privacy@opencertacademy.com for data subjects (domain not registered yet).

## Severity

| Level | Example | Response time |
|---|---|---|
| Critical | Personal data exposed, admin account taken over, server compromised | Start within 1 hour |
| High | Site down, active attack on sign-in, exam question bank scraped | Start within 4 hours |
| Medium | Single account compromised, vulnerability reported but not exploited | Within 1 working day |
| Low | Spam sign-ups, scanning noise | Next review |

## Steps

1. **Record**: open an incident note with time (UTC), who reported it, what was seen. Keep a timeline from this moment.
2. **Contain**: block attacker IPs at Cloudflare, revoke sessions (`DELETE FROM sessions` ends every session; users sign in again), rotate `OCA_SECRET` if session or token forgery is suspected, take the site offline behind a Cloudflare maintenance page if data is leaking.
3. **Preserve evidence**: before changing the server, take a provider snapshot of the VM disk, copy `/var/log/caddy/`, the journal (`journalctl -o export`), `/var/log/audit/` and the database file. Record SHA-256 hashes.
4. **Investigate**: what was accessed, from where, since when, through which weakness. Use Caddy logs (no IPs stored, but paths and times), the app request log, auditd and Cloudflare analytics.
5. **Eradicate and recover**: patch the weakness, rebuild the VM from the hardening kit if the server is suspect, restore the database from Litestream (see `restore-runbook.md`), rotate every secret in `/etc/oca/oca.env` and the SMTP and storage keys.
6. **Notify** (see below).
7. **Review**: within two weeks, write what happened, why, what changed. Add tests or checks so it cannot recur silently.

## Breach notification

A personal data breach is any security incident that leads to loss, change, disclosure or unauthorized access to personal data (account emails, password hashes, progress, TOTP secrets).

- **GDPR (EU users)**: notify the lead supervisory authority within **72 hours** of becoming aware, unless the breach is unlikely to result in a risk to people. If the risk is high, tell affected users without undue delay.
- **LGPD (Brazil)**: notify the ANPD and affected users within the deadline in the ANPD's current regulation (three working days under the 2024 regulation) when the breach can cause relevant risk or damage.
- **Other countries**: the legal contact checks local rules (for example US state laws) for the users affected.

The notice to users says what happened, what data was involved, what we did, what they should do (for example change their password, turn on two-step sign-in), and how to contact us. It is sent in the user's site language.

Keep a record of every breach, including those not notified, with the reasoning.

## After the incident

- Update `docs/security/launch-checklist.md` if a control failed.
- Add the timeline and evidence to `docs/security/evidence/incident-<date>/` (no personal data in the repository).
