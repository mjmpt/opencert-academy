#!/bin/sh
# Build a release bundle for the VM (run in WSL or any Linux with Go):
#   sh deploy/package.sh            (from app/)
# Output: app/dist/oca-<UTC stamp>.tar.gz and .tar.gz.sha256
# The bundle holds bin/oca (linux/amd64, static), site/ (data, content, style
# list) and deploy/ (unit, Caddyfile, env example, install.sh, hardening kit).
# It refuses to build when the content rules fail.
set -eu
APP=$(cd "$(dirname "$0")/.." && pwd)
ROOT=$(cd "$APP/.." && pwd)
cd "$APP"
export PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local
STAMP=$(date -u +%Y%m%d-%H%M%S)
NAME="oca-$STAMP"
OUT="$APP/dist/$NAME"
rm -rf "$OUT"
mkdir -p "$OUT/bin" "$OUT/site/tools"

echo "== vet and content rules"
go vet ./...
OCA_ROOT="$ROOT" go run ./cmd/oca check

echo "== build"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags '-s -w' -o "$OUT/bin/oca" ./cmd/oca

echo "== site files"
cp -r "$ROOT/data" "$ROOT/content" "$OUT/site/"
cp -r "$ROOT/tools/style" "$OUT/site/tools/"
# Freshness snapshots and reports are for the editors, not for the server.
rm -rf "$OUT/site/data/freshness" "$OUT/site/content/_templates"
cp -r "$APP/deploy" "$OUT/deploy"
rm -f "$OUT/deploy/package.sh"

echo "== bundle"
tar -C "$APP/dist" -czf "$OUT.tar.gz" "$NAME"
(cd "$APP/dist" && sha256sum "$NAME.tar.gz" > "$NAME.tar.gz.sha256")
rm -rf "$OUT"
ls -l "$OUT.tar.gz"
cat "$OUT.tar.gz.sha256"
