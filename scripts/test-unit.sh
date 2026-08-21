#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> unit tests (no DB)"
go test ./... -count=1 -v

echo "==> vet"
go vet ./...
