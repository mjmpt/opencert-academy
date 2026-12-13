# OpenCert Academy app

One Go binary (`oca`) with server-rendered HTML, SQLite in WAL mode (pure Go driver, no cgo) and no client framework. It runs in two modes:

- **`oca local`** (the default, what a double click runs): the offline desktop edition. Listens on `127.0.0.1:8642` (any free port if that one is taken), opens the browser, keeps data in the user's config folder, uses local profiles (a name, no email or password) and makes no network calls.
- **`oca serve`**: a hosted site with accounts, email verification, two-step sign-in, a consent ledger and retention jobs, configured by environment variables (below).

## Commands

Run from `app/` on Linux, macOS or WSL (Go 1.27.5 or newer).

```
go run ./cmd/oca local            # offline edition; flags: -port 8642, -data <folder>, -no-browser
go run ./cmd/oca serve            # hosted mode, default 127.0.0.1:8080
go run ./cmd/oca static -out <dir>  # browser edition: static PWA site for GitHub Pages (the live site)
go run ./cmd/oca check            # content rules (objectives, sources, answers, reviews)
go run ./cmd/oca check -links     # also fetch every source URL and its expect phrases
go run ./cmd/oca lint             # style and Markdown checks using tools/style/banned.txt
go run ./cmd/oca freshness        # snapshot vendor pages, report changes since the last run
go test ./...                     # unit and end-to-end tests
sh scan.sh [-links]               # gofmt, vet, tests, lint, content rules, govulncheck, gosec (same as CI)
sh deploy/desktop.sh              # desktop packages for Windows, macOS and Linux (x64 and Arm) in dist/desktop/
sh dev-wsl.sh                     # hosted-mode dev server on 127.0.0.1:8091, private preview, drafts on
sh loadtest.sh                    # 2-CPU server on :8092 plus cmd/loadtest; results in docs/load-test.md
```

On Windows with Smart App Control on, locally built unsigned binaries are blocked; run the commands inside WSL, for example `wsl -d Ubuntu -- sh app/dev-wsl.sh`.

## Layout

```
cmd/oca/              entry point: local, serve, static (browser edition), check, lint, consent-verify, freshness
cmd/loadtest/         GET load generator with latency percentiles and gzip page sizes
internal/content/     registry, lesson and question loading, publishing rules, link checker, freshness report
internal/lint/        style lint (Go port of tools/style/lint.ps1)
internal/i18n/        UI strings in 17 languages (locales/*.json) and language detection
internal/store/       SQLite: users and local profiles, sessions, tokens, attempts, progress, reports, TOTP, consent ledger, contact messages
internal/auth/        argon2id, HIBP range check, rate limiter, TOTP, recovery codes, AES-GCM sealer
internal/mail/        SMTP relay or a dev outbox folder
internal/qr/          QR codes for TOTP setup
internal/sim/         simulation builder (domain weights, least-seen questions first), scoring, question-set signatures
internal/web/         routes, middleware, handlers, templates, static files, legal texts
deploy/               systemd unit, Caddyfile, env example, hardening kit, desktop packaging (desktop.sh, desktop/)
```

## Configuration of `oca serve` (environment)

| Variable | Default | Meaning |
|---|---|---|
| `OCA_ADDR` | `127.0.0.1:8080` | listen address |
| `OCA_BASE_URL` | `http://` + addr | public origin used in email links and the Origin check |
| `OCA_SECURE` | `0` | `1` behind HTTPS: `__Host-` cookies with Secure, HSTS |
| `OCA_PRIVATE` | `1` | private preview: only allowlisted accounts can sign up and browse |
| `OCA_ALLOWLIST` | empty | comma-separated invited emails |
| `OCA_ADMINS` | empty | comma-separated emails that may open `/admin/` (they also need a confirmed email and two-step sign-in) |
| `OCA_ALLOW_DRAFTS` | `0` | include draft items in simulations |
| `OCA_TRUST_PROXY` | `0` | read the client IP from `CF-Connecting-IP` for rate limits |
| `OCA_SECRET` | generated in `var/secret.key` | 64 hex chars; HMAC key for CSRF and question sets |
| `OCA_SMTP_HOST`, `_PORT`, `_USER`, `_PASS`, `OCA_MAIL_FROM` | empty | mail relay; empty writes `.eml` files to `var/outbox/` |
| `OCA_HIBP` | `1` | breached-password check; `0` for offline work |
| `OCA_CONTACT_TO` | empty | mailbox for Contact page messages (always stored too) |
| `OCA_SUPPORT_URL` | empty | https donation page; empty hides every support link |
| `OCA_ROOT` | next to the binary, else found by walking up | project folder holding `data/` and `content/` (desktop packages store courses in `data/content.zip`) |
| `OCA_VAR` | `app/var` | database, outbox, dev secret |

## Security notes for `oca local`

- Binds to 127.0.0.1 only. Requests whose `Host` is not `127.0.0.1`, `localhost` or `::1` get 421, which stops DNS rebinding from a web page.
- Every POST needs a CSRF token bound to a cookie and passes an Origin check, so other sites cannot change a profile.
- No email, password, two-step, contact or admin routes are registered. Breached-password lookups are off and nothing is sent anywhere.
