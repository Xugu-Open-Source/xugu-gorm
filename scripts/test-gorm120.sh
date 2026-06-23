#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -z "${XUGU_TEST_DSN:-}" ]]; then
  echo "warning: XUGU_TEST_DSN is not set; integration tests will skip." >&2
fi

echo "==> ensure gorm.io/gorm v1.20.12 (v1.20.0-xugu branch)"
go get gorm.io/gorm@v1.20.12
go mod tidy

echo "==> unit tests"
go test ./xggorm/ -count=1

echo "==> integration tests (gorm120)"
go test ./xggorm/ -tags="integration,gorm120" -count=1 -v
