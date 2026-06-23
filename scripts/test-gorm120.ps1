$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

if (-not $env:XUGU_TEST_DSN) {
    Write-Warning "XUGU_TEST_DSN is not set; integration tests will skip."
}

Write-Host "==> ensure gorm.io/gorm v1.20.12 (v1.20.0-xugu branch)" -ForegroundColor Yellow
go get gorm.io/gorm@v1.20.12
go mod tidy

Write-Host "==> unit tests" -ForegroundColor Cyan
go test ./xggorm/ -count=1

Write-Host "==> integration tests (gorm120)" -ForegroundColor Cyan
go test ./xggorm/ -tags="integration,gorm120" -count=1 -v
