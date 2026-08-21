$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")

function Invoke-Go {
	& go @args
	if ($LASTEXITCODE -ne 0) {
		throw "go $args failed with exit code $LASTEXITCODE"
	}
}

Write-Host "==> unit tests (no DB)" -ForegroundColor Cyan
Invoke-Go test ./... -count=1 -v

Write-Host "==> vet" -ForegroundColor Cyan
Invoke-Go vet ./...
