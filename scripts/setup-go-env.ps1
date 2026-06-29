# Sets up Go environment for this repo (session only) and builds the project
$GOBIN = "C:\Program Files\Go\bin"
if ($env:Path -notlike "*$GOBIN*") {
    $env:Path = "$GOBIN;$env:Path"
}
if (-not $env:GOPATH) {
    $env:GOPATH = "$env:USERPROFILE\go"
}

Write-Host "GOPATH=$env:GOPATH"
Write-Host "GOROOT=$(go env GOROOT)"
Write-Host "go version: $(go version)"

Write-Host "Running: go build ./..."
go build ./...
if ($LASTEXITCODE -eq 0) {
    Write-Host "Build succeeded"
} else {
    Write-Host "Build failed with exit code $LASTEXITCODE"
}
