#!/bin/sh
# Full check for OpenCert Academy. Runs on Linux (the VM, WSL or CI).
# Usage: sh scan.sh [-links]
#   -links  also fetch every cited source page (needs internet).
# Needs Go on PATH plus govulncheck and gosec in $(go env GOPATH)/bin:
#   go install golang.org/x/vuln/cmd/govulncheck@latest
#   go install github.com/securego/gosec/v2/cmd/gosec@latest
#
# The stages are independent, so they run in parallel and each stage logs to
# its own file (printed only on failure). Wall time is the slowest stage
# (usually go test) instead of the sum of all stages. Tests use caching
# (no -count=1): Go re-runs a package whenever its inputs change, and the
# tests read the content tree through tracked file opens, so a cached pass
# means the same inputs passed before.
set -eu
cd "$(dirname "$0")"
BIN=$(go env GOPATH)/bin
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM

echo "== gofmt"
out=$(gofmt -l .)
if [ -n "$out" ]; then echo "$out"; echo "gofmt: files above need formatting"; exit 1; fi

# Build the oca binary once for the lint and content stages.
go build -o "$TMP/oca" ./cmd/oca

pids=""
launch() {
	name=$1; shift
	"$@" >"$TMP/$name.log" 2>&1 &
	pids="$pids $!:$name"
}

launch vet go vet ./...
launch test go test ./...
launch banktest python3 -B -m unittest discover -s ../tools/content -p 'test_review_bank.py'
launch lint "$TMP/oca" lint
if [ "${1:-}" = "-links" ]; then
	launch check "$TMP/oca" check -release -links
else
	launch check "$TMP/oca" check -release
fi
launch vulncheck "$BIN/govulncheck" ./...
# Excluded rules, reviewed 2026-11-21:
#   G104  unhandled errors: only on best-effort cleanup (rollback, close, last-seen
#         update, response write). Errors that matter for security are handled.
#   G304  file path from variable: every path comes from operator config
#         (OCA_ROOT, OCA_VAR) or a walk under the content root, never from a request.
# Other findings that were reviewed carry a "#nosec Gxxx -- reason" comment in the code.
launch gosec "$BIN/gosec" -quiet -exclude=G104,G304 ./...

fail=0
for entry in $pids; do
	pid=${entry%%:*}
	name=${entry#*:}
	if wait "$pid"; then
		echo "ok: $name"
	else
		echo "FAIL: $name"
		cat "$TMP/$name.log"
		if [ "${GITHUB_ACTIONS:-}" = "true" ]; then
			# Surface the first failing lines as annotations so the run summary shows them
			# even when the raw step log is not available.
			sed -n '1,60p' "$TMP/$name.log" | tr -d '\r' | while IFS= read -r line; do
				line=$(printf '%s' "$line" | tr '%' ' ' | cut -c1-200)
				[ -n "$line" ] && echo "::error title=scan.sh $name::$line"
			done
		fi
		fail=1
	fi
done
[ "$fail" = 0 ] || exit 1

if [ -n "${OCA_CLOUDPLUS_QA_EXPORT:-}" ]; then
	python3 ../tools/content/review_bank.py "$OCA_CLOUDPLUS_QA_EXPORT" cloudplus en ja --release-qa
fi

echo "All checks passed."
