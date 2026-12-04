#!/bin/sh
# Load test on Linux (WSL or a spare VM; never production).
# Starts a public-mode server limited to 2 CPUs on port 8092 with a throwaway
# database, runs cmd/loadtest, prints the server's memory, then stops it.
set -eu
cd "$(dirname "$0")"
TMP=$(mktemp -d)
trap 'kill $PID 2>/dev/null || true; rm -rf "$TMP"' EXIT

go build -o "$TMP/oca" ./cmd/oca
OCA_ADDR=127.0.0.1:8092 OCA_VAR="$TMP/var" OCA_PRIVATE=0 OCA_ALLOW_DRAFTS=1 OCA_HIBP=0 GOMAXPROCS=2 \
  "$TMP/oca" serve >"$TMP/log" 2>&1 &
PID=$!
for i in 1 2 3 4 5 6 7 8 9 10; do
  if curl -fs http://127.0.0.1:8092/healthz >/dev/null; then break; fi
  sleep 0.5
done

rss() { awk '/VmRSS|VmHWM/ {printf "%s %s %s  ", $1, $2, $3}' /proc/$PID/status; echo; }
echo "server memory before: $(rss)"
go run ./cmd/loadtest -base http://127.0.0.1:8092 -c "${C:-50}" -d "${D:-20s}" \
  /en/ /pt-br/ /en/exams/az-900/ \
  /en/exams/az-900/lessons/az900-l-1.1/ /en/exams/az-900/lessons/az900-l-2.3/ \
  /pt-br/exams/az-900/lessons/az900-l-2.3/ /en/login/ /static/style.css
echo "server memory after:  $(rss)"
