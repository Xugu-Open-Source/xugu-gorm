$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

Write-Host "==> unit tests (no DB)" -ForegroundColor Cyan
go test ./xggorm/ -count=1 -v
