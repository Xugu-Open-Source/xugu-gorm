#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -z "${XUGU_TEST_DSN:-}" ]]; then
	printf '%s\n' "XUGU_TEST_DSN is required for integration tests." >&2
	exit 2
fi

echo "==> unit tests"
go test ./... -count=1

echo "==> common integration tests (no gorm120/gorm125)"
go test ./... -tags=integration -count=1 -v
