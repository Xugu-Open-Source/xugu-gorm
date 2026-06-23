$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

if (-not $env:XUGU_TEST_DSN) {
    Write-Warning "XUGU_TEST_DSN is not set; integration tests will skip."
}

Write-Host "==> unit tests" -ForegroundColor Cyan
go test ./xggorm/ -count=1

Write-Host "==> common integration tests (no gorm120/gorm125)" -ForegroundColor Cyan
go test ./xggorm/ -tags=integration -count=1 -v
