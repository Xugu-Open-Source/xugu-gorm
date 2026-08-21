$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

function Invoke-Go {
	& go @args
	if ($LASTEXITCODE -ne 0) {
		throw "go $args failed with exit code $LASTEXITCODE"
	}
}

if (-not $env:XUGU_TEST_DSN) {
	throw "XUGU_TEST_DSN is required for integration tests."
}

Write-Host "==> unit tests" -ForegroundColor Cyan
Invoke-Go test ./... -count=1

Write-Host "==> common integration tests (no gorm120/gorm125)" -ForegroundColor Cyan
Invoke-Go test ./... -tags=integration -count=1 -v
