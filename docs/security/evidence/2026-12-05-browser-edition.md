# Evidence: browser edition gate, 2026-12-05

Items B1 to B9 in `../launch-checklist.md`.

## Full scan (`app/scan.sh`, native-disk copy in WSL Ubuntu 26.04, Go 1.27.4)

```
== go test
ok  	opencertacademy.com/oca/internal/auth
ok  	opencertacademy.com/oca/internal/content
ok  	opencertacademy.com/oca/internal/i18n
ok  	opencertacademy.com/oca/internal/lint
ok  	opencertacademy.com/oca/internal/qr
ok  	opencertacademy.com/oca/internal/sim
ok  	opencertacademy.com/oca/internal/store
ok  	opencertacademy.com/oca/internal/web
== style lint
Style lint clean (17499 files).
== content rules
4168 lessons, 13152 questions, 0 problem(s).
== govulncheck
No vulnerabilities found.
== gosec
All checks passed.
```

## Static build

`go run ./cmd/oca static -out <dir> -base /opencert-academy -repo https://github.com/mjmpt/opencert-academy`

```
static site: 5272 pages, 5448 files, 304.6 MB (15s)
```

The build fails on any internal link without a page; it passed with 0 missing.

Search of the built HTML and JavaScript:

- `<script>`, `<link>` or `<img>` pointing to another domain: none.
- `document.cookie`: not used.
- `unsafe-inline` in any page CSP: none.

## GitHub settings (GitHub REST API)

- Repository visibility: public.
- Pages: `build_type: workflow`, `https_enforced: true`, URL https://mjmpt.github.io/opencert-academy/.
- Secret scanning: enabled. Push protection: enabled. Open secret scanning alerts: 0.
- Private vulnerability reporting: enabled 2026-12-05.
- CI workflow `ci`: last runs on `main` all succeeded.
