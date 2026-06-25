$ErrorActionPreference = "Stop"
if (-not $env:XUGU_TEST_DSN) {
    Write-Error "XUGU_TEST_DSN is required"
}
go test ./xggorm/ -tags="integration,gorm1911" -count=1 -v
