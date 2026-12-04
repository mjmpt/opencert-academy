#!/bin/sh
# Helper for running Go commands in WSL from Windows:
#   wsl -d Ubuntu -- sh app/wsl-run.sh go test ./...
set -eu
export PATH=/usr/local/go/bin:/root/go/bin:$PATH GOTOOLCHAIN=local
cd "$(dirname "$0")"
exec "$@"
