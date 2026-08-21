$ErrorActionPreference = "Stop"
$script = Join-Path $PSScriptRoot "test-blackbox.sh"

if (-not $env:XUGU_GORM_CANDIDATE_SHA) {
	throw "XUGU_GORM_CANDIDATE_SHA is required for black-box tests."
}
$bash = Get-Command bash -ErrorAction SilentlyContinue
if (-not $bash) {
	throw "bash is required to run the exact-candidate module-proxy black-box gate."
}
& $bash.Source $script
if ($LASTEXITCODE -ne 0) {
	throw "exact-candidate black-box gate failed with exit code $LASTEXITCODE"
}
