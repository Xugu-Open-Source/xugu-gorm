$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

& (Join-Path $PSScriptRoot "test-unit.ps1")

Write-Host ""
& (Join-Path $PSScriptRoot "test-integration.ps1")

Write-Host ""
& (Join-Path $PSScriptRoot "test-gorm125.ps1")

Write-Host ""
Write-Host "==> gorm120 suite (may fail until v1.20.0-xugu branch is ready)" -ForegroundColor Yellow
& (Join-Path $PSScriptRoot "test-gorm120.ps1")
