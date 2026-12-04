#!/bin/sh
# Full check for OpenCert Academy. Runs on Linux (the VM, WSL or CI).
# Usage: sh scan.sh [-links]
#   -links  also fetch every cited source page (needs internet).
# Needs Go on PATH plus govulncheck and gosec in $(go env GOPATH)/bin:
#   go install golang.org/x/vuln/cmd/govulncheck@latest
#   go install github.com/securego/gosec/v2/cmd/gosec@latest
set -eu
cd "$(dirname "$0")"
BIN=$(go env GOPATH)/bin

echo "== gofmt"
out=$(gofmt -l .)
if [ -n "$out" ]; then echo "$out"; echo "gofmt: files above need formatting"; exit 1; fi

echo "== go vet"
go vet ./...

echo "== go test"
go test -count=1 ./...

echo "== style lint"
go run ./cmd/oca lint

echo "== content rules"
if [ "${1:-}" = "-links" ]; then go run ./cmd/oca check -links; else go run ./cmd/oca check; fi

echo "== govulncheck"
"$BIN/govulncheck" ./...

echo "== gosec"
# Excluded rules, reviewed 2026-11-21:
#   G104  unhandled errors: only on best-effort cleanup (rollback, close, last-seen
#         update, response write). Errors that matter for security are handled.
#   G304  file path from variable: every path comes from operator config
#         (OCA_ROOT, OCA_VAR) or a walk under the content root, never from a request.
# Other findings that were reviewed carry a "#nosec Gxxx -- reason" comment in the code.
"$BIN/gosec" -quiet -exclude=G104,G304 ./...

echo "All checks passed."
