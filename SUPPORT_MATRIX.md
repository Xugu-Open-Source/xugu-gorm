# XuGu GORM v1.9.10 Support Matrix

This candidate targets only `github.com/jinzhu/gorm v1.9.10`. Results are separated by evidence identity; `untested` and `blocked` are not support claims.

## Current Candidate Evidence

| Layer | Evidence | Status |
|---|---|---|
| Dependency identity | `go.mod` requires `github.com/jinzhu/gorm v1.9.10` | PASS |
| Offline contracts | Type/DDL mapping, fail-fast unknown types, quoting, versions, metadata SQL/diagnostics, MERGE validation, savepoints | PASS when recorded in the SHA-bound external report |
| Static checks | `gofmt`, `go test ./... -count=1`, `go vet ./...`, integration-tag compile, shell/CI contracts | PASS when recorded in the SHA-bound external report |
| Independent consumer | Full candidate SHA, temporary module proxy, `GOWORK=off`, no `replace`, resolved version and sum from `go list -m -json` | PASS when recorded in the SHA-bound external report |
| XuGu live integration | CRUD, migrations, metadata isolation, MERGE, transaction/savepoint, concurrency, cleanup, query behavior | BLOCKED until an authorized isolated `XUGU_TEST_DSN` is provided |
| XuGu live black-box | Public registration/Open/MERGE/savepoint/final cleanup from the exact candidate module | BLOCKED until an authorized isolated `XUGU_TEST_DSN` is provided |

## Capability Boundaries

| Capability | Current boundary |
|---|---|
| Metadata | Queries constrain current `DATABASE()` and `CURRENT_SCHEMA()` and join catalogs by composite IDs; real-server catalog field assumptions remain unverified for this candidate |
| MERGE | Empty/duplicate identifiers, non-source conflict/update columns, contradictory do-nothing/update options, bad row widths, nil quote functions, empty table/data, and oversized batches fail before SQL execution |
| Unknown field types | Fail fast by panic; an empty SQL type is never silently emitted |
| Version parsing | Accepts bounded two/three-segment numeric XuGu version tokens and rejects malformed input explicitly |
| Batch `Create` with slices | Unsupported GORM v1.9.10 upstream boundary; use explicit application batching |
| `FOR UPDATE` | Expected XuGu syntax/capability rejection is tested against an existing row; requires current live evidence |
| Lock timeout/deadlock | Untested and unsupported |
| Forced process termination cleanup | Outside Go cleanup guarantees; use an isolated database/schema with external expiry cleanup |
| GORM v2 | Out of scope and unsupported |

## Historical Evidence

The repository's 2026-07-31 records refer to the old public `v1.9.10-xugu` tag at `aceddec7a45311f0df3173d68b642f649051df16`. Those runs do not validate this rebuilt candidate and cannot satisfy its acceptance gates.
