if (-not $env:XUGU_TEST_DSN) {
  Write-Host "XUGU_TEST_DSN not set, integration tests will skip"
}
go test -tags=integration ./xggorm/ -count=1 -v
