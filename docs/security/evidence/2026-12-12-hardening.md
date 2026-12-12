# Evidence: security scan and hardening, 2026-12-12

Scope: manual audit of `app/`, the GitHub workflows, the deploy files and the
live browser edition, plus the automated gate in `app/scan.sh`. Hosted edition
items below describe the code state only. They are not PASS marks: the hosted
gate in `../launch-checklist.md` still needs evidence from the production VM.

## Automated gate (2026-12-12, this host, Go 1.27.5 via GOTOOLCHAIN)

CI secret scan patterns over tracked files:

```
secret scan clean (grep exit 1)
```

`sh scan.sh` before the hardening edits, and again after them:

```
== gofmt
ok: vet
ok: test
ok: lint
ok: check
ok: vulncheck
ok: gosec
All checks passed.
```

## Live checks

- Hosted server (`oca serve`, smoke run on 127.0.0.1 with a scratch data
  folder): `Content-Security-Policy: default-src 'none'; script-src 'self';
  style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self';
  object-src 'none'; form-action 'self'; frame-ancestors 'none'; base-uri
  'none'`, plus `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
  `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy`
  with camera, microphone, geolocation, payment and usb denied, COOP and CORP
  `same-origin`, and `Cache-Control: no-store` on HTML pages. HSTS correctly
  absent with `OCA_SECURE` unset, and the new startup warning fired.
- Browser edition (`https://opencertacademy.org/`): the same CSP in a meta
  element on the home page. `/.well-known/security.txt` returned 404 before
  the fix below; it is written by the static build now. The first deploy still
  returned 404 because `upload-pages-artifact` excludes dot paths by default;
  `pages.yml` now sets `include-hidden-files: true` (follow-up commit), and
  the live URL returned 200 after that deploy.

## Hardening changes in this pass

1. Mail header injection: `internal/mail` now validates CR and LF in the
   sender, recipient, reply-to and subject for both senders. The outbox path
   previously skipped the check that SMTP already had. Tests in
   `internal/mail/mail_test.go`.
2. Password reset codes: rejection sampling in `newResetCode` so every digit
   is equally likely (the old `byte % 10` favoured digits 0 to 5 slightly).
3. `app/deploy/oca.env.example`: `OCA_ALLOW_DRAFTS` default flipped from 1 to
   0. `install.sh` copies this file to `/etc/oca/oca.env` on a fresh install,
   so the old default would have published draft items on a new VM.
4. `oca serve` startup warnings: it now logs a warning when `OCA_SECURE` is
   not 1 and when `OCA_SECRET` is unset (generated key fallback), so a
   production misconfiguration is visible in the journal.
5. Language and theme cookies now use the `__Host-` prefix in secure mode like
   the session, CSRF and MFA cookies already did. Reads accept the prefixed
   name first and the plain name second, so existing cookies keep working:
   `cookieValue` in `internal/web/server.go`, `Detect` in
   `internal/i18n/i18n.go`.
6. `clientIP` only accepts proxy header values that parse as an IP address;
   anything else falls back to the peer address (`internal/web/server.go`).
7. `localPath` also rejects percent-encoded host-relative forms
   (`/%2f%2fevil.com`, `/%5cevil.com`) after decoding. Cases added to
   `TestLocalPath`.
8. `store.Open` pins the database, WAL and SHM files to mode 0600 after
   migration, on top of the 0700 data folder and UMask 0077 in the unit.
   Test in `internal/store/store_open_test.go`.
9. The static build writes `.well-known/security.txt` (RFC 9116) naming the
   private vulnerability reporting page from `SECURITY.md`. New gate row B10;
   `TestStaticExport` asserts the file exists, and a local build produced:
   `Contact: https://github.com/mjmpt/opencert-academy/security/advisories/new`
   with a one year `Expires` and the `Canonical` link to `SECURITY.md`.

## Checked and left as is

- HIBP breach check fails open with a logged warning when the service is
  down. Deliberate availability trade, documented in `passwordProblem`.
- Argon2id parameters (m=19 MiB, t=2, p=1) sit at the OWASP floor and match
  the 2 GB VM budget; concurrent hashes are capped by `hashSlots`.
- Sessions expire absolutely after 30 days with no idle timeout; `last_seen`
  is tracked for retention. Session IDs are rotated at login and all sessions
  end on password change or reset.
- GitHub Pages sends `Access-Control-Allow-Origin: *` on static files. That
  is platform behaviour on public content with no cookies or credentials;
  the site itself sets no CORS headers.
- No `Cross-Origin-Embedder-Policy` header: the site loads nothing from other
  origins today, so there is no cross-origin credentialless resource to
  isolate; adding COEP would need a browser test round for no current gain.
- Checklist B9 still says "workflow_dispatch only" while `pages.yml` also
  runs on push to `main`. Text drift noted here; the gate intent (built in
  CI, zero missing links) still holds. Fix the B9 wording with the next
  checklist edit by the owner.
