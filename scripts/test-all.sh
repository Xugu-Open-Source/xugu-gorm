#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

"$(dirname "$0")/test-unit.sh"
"$(dirname "$0")/test-integration.sh"
"$(dirname "$0")/test-blackbox.sh"
