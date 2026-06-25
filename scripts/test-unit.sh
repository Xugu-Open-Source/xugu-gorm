#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> unit tests (no DB)"
go test ./xggorm/ -count=1 -v
