#!/usr/bin/env bash
set -euo pipefail
: "${XUGU_TEST_DSN:?set XUGU_TEST_DSN before running integration tests}"
go test -tags=integration ./xggorm/ -count=1 -v
