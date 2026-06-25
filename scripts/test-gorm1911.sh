#!/usr/bin/env bash
set -euo pipefail
: "${XUGU_TEST_DSN:?XUGU_TEST_DSN is required}"
go test ./xggorm/ -tags="integration,gorm1911" -count=1 -v
