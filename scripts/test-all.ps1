$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

& (Join-Path $PSScriptRoot "test-unit.ps1")

Write-Host ""
& (Join-Path $PSScriptRoot "test-integration.ps1")

Write-Host ""
& (Join-Path $PSScriptRoot "test-gorm1911.ps1")
