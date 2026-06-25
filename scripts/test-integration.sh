#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -z "${XUGU_TEST_DSN:-}" ]]; then
  echo "warning: XUGU_TEST_DSN is not set; integration tests will skip." >&2
fi

echo "==> unit tests"
go test ./xggorm/ -count=1

echo "==> common integration tests (no gorm120/gorm125)"
go test ./xggorm/ -tags=integration -count=1 -v
