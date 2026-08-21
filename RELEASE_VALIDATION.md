# Release Validation

A XuGu GORM v1.9.10 baseline is releasable only when all three test layers pass for the same immutable candidate commit.

1. Run `scripts/test-unit.ps1` or `scripts/test-unit.sh`.
2. Set `XUGU_TEST_DSN` to an authorized, isolated XuGu test database and run
   `scripts/test-integration.ps1` or `scripts/test-integration.sh` twice.
3. Set `XUGU_GORM_CANDIDATE_SHA` to the full 40-character candidate commit and run
   `scripts/test-blackbox.ps1` or `scripts/test-blackbox.sh`. The gate builds a
   temporary module proxy, strictly verifies the resolved pseudo-version through
   `go list -m -json`, and records the candidate module zip SHA-256 digest.
4. Update `SUPPORT_MATRIX.md` with the exact framework, driver, server, mode,
   date, commands, and outcomes. Do not mark a combination verified without
   its recorded command result.
5. Confirm no credentials, host names, database names, test dumps, or other
   sensitive connection details appear in the diff.

The black-box consumer must resolve the temporary candidate module with `GOWORK=off` and without a local `replace`. A source-tree test does not substitute for this release gate.

The local candidate pseudo-version is exempted from the public checksum database only through process-scoped `GONOSUMDB=github.com/Xugu-Open-Source/xugu-gorm`; all other dependencies retain normal sumdb verification. Do not set `GOSUMDB=off`.

## CI

The `unit` workflow job runs formatting, vet, and unit tests for each change.
The `live` job is manually dispatched and consumes `XUGU_TEST_DSN` only from
repository secrets. It never logs the DSN and also runs the black-box gate.

An unsuccessful or unavailable published-module download leaves the black-box
gate unverified and blocks baseline acceptance.
