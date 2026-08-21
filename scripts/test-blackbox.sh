#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
: "${XUGU_GORM_CANDIDATE_SHA:?XUGU_GORM_CANDIDATE_SHA is required for black-box tests.}"

if [[ ! "$XUGU_GORM_CANDIDATE_SHA" =~ ^[0-9a-f]{40}$ ]]; then
	echo "XUGU_GORM_CANDIDATE_SHA must be a full lowercase 40-character commit SHA" >&2
	exit 2
fi
resolved_sha="$(git -C "$root" rev-parse "${XUGU_GORM_CANDIDATE_SHA}^{commit}")"
if [[ "$resolved_sha" != "$XUGU_GORM_CANDIDATE_SHA" ]]; then
	echo "candidate SHA did not resolve exactly" >&2
	exit 2
fi

module="github.com/Xugu-Open-Source/xugu-gorm"
module_path="github.com/!xugu-!open-!source/xugu-gorm"
timestamp="$(git -C "$root" show -s --format=%cI "$resolved_sha" | tr -d ':-' | sed -E 's/T([0-9]{6}).*/\1/; s/\+.*//')"
version="v0.0.0-${timestamp}-${resolved_sha:0:12}"
temp="$(mktemp -d -p "${TEMP:-${TMP:-/tmp}}")"
trap 'rm -rf "$temp"' EXIT
proxy_url="file://$temp/proxy"
if command -v cygpath >/dev/null 2>&1; then
	proxy_url="file:///$(cygpath -m "$temp/proxy")"
fi
proxy="$temp/proxy/$module_path/@v"
consumer="$temp/consumer"
mkdir -p "$proxy" "$consumer"
printf '%s' "$version" > "$proxy/list"
printf '{"Version":"%s","Time":"%s"}\n' "$version" "$(git -C "$root" show -s --format=%cI "$resolved_sha")" > "$proxy/$version.info"
git -C "$root" show "$resolved_sha:go.mod" > "$proxy/$version.mod"
git -C "$root" archive --format=zip --prefix="$module@$version/" "$resolved_sha" -- . ':(exclude)tests/blackbox' > "$proxy/$version.zip"
artifact_sha256="$(sha256sum "$proxy/$version.zip" | awk '{print $1}')"
cp -R "$root/tests/blackbox/." "$consumer/"
cd "$consumer"

if [[ -e go.work ]]; then
	echo "black-box consumer must not contain a go.work file" >&2
	exit 1
fi
if grep -Eq '^replace ' go.mod; then
	echo "black-box go.mod must not contain a replace directive" >&2
	exit 1
fi
GOWORK=off GONOSUMDB="$module" GOPROXY="$proxy_url,${GOPROXY:-https://proxy.golang.org,direct}" go mod edit -require="$module@$version"
GOWORK=off GONOSUMDB="$module" GOPROXY="$proxy_url,${GOPROXY:-https://proxy.golang.org,direct}" go mod tidy
GOWORK=off GONOSUMDB="$module" GOPROXY="$proxy_url,${GOPROXY:-https://proxy.golang.org,direct}" go mod download "$module@$version"
module_json="$(GOWORK=off GONOSUMDB="$module" GOPROXY="$proxy_url,${GOPROXY:-https://proxy.golang.org,direct}" go list -m -json "$module@$version")"
resolved_version="$(printf '%s\n' "$module_json" | awk -F'"' '/"Version"/ {print $4; exit}')"
if [[ "$resolved_version" != "$version" || ! "$artifact_sha256" =~ ^[0-9a-f]{64}$ ]]; then
	echo "resolved candidate identity mismatch: version=$resolved_version artifact_sha256=$artifact_sha256" >&2
	exit 1
fi
printf 'candidate_sha=%s\nresolved_version=%s\ncandidate_artifact_sha256=%s\n' "$resolved_sha" "$resolved_version" "$artifact_sha256"
if [[ -n "${XUGU_TEST_DSN:-}" ]]; then
	GOWORK=off GONOSUMDB="$module" GOPROXY="$proxy_url,${GOPROXY:-https://proxy.golang.org,direct}" go test . -count=1 -v
else
	echo "==> exact-candidate black-box build only (XUGU_TEST_DSN not set)"
	GOWORK=off GONOSUMDB="$module" GOPROXY="$proxy_url,${GOPROXY:-https://proxy.golang.org,direct}" go test . -run '^$' -count=1
fi
