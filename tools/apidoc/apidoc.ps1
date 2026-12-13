param([ValidateSet("generate","serve","watch","diff","test")][string]$Command = "serve")
$previousWork = $env:GOWORK
Push-Location -LiteralPath $PSScriptRoot
try {
    $env:GOWORK = "off"
    if ($Command -eq "test") { go test ./... } else { go run . $Command }
    if ($LASTEXITCODE -ne 0) { throw "apidoc exit code $LASTEXITCODE" }
} finally {
    $env:GOWORK = $previousWork
    Pop-Location
}
