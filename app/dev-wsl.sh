#!/bin/sh
# Development server inside WSL (Ubuntu) or any Linux shell.
# Private preview, drafts visible, no HIBP calls, mail goes to the outbox.
# The database lives on the Linux filesystem: SQLite WAL is unreliable on /mnt/c.
set -eu
export PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local
export OCA_ADDR=${OCA_ADDR:-127.0.0.1:8091}
export OCA_VAR=${OCA_VAR:-$HOME/oca-var}
export OCA_ALLOWLIST=${OCA_ALLOWLIST:-tester@example.test}
export OCA_ADMINS=${OCA_ADMINS:-tester@example.test}
export OCA_ALLOW_DRAFTS=1 OCA_HIBP=0 OCA_PRIVATE=1
cd "$(dirname "$0")"
exec go run ./cmd/oca serve
