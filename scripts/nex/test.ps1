#Requires -Version 7.0
param([switch]$Race, [switch]$CrossPlatform)
$ErrorActionPreference = 'Stop'
Push-Location "$PSScriptRoot\..\.."
$original = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED
try {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = 'windows', 'amd64', '0'
    $packages = './nex/...', './packaging/nex', './client/firewall/uspfilter/forwarder', './client/internal/updater'
    go test -count=1 -tags devcert,nexbird @packages
    if ($LASTEXITCODE) { throw 'Windows tests failed' }
    go test -count=1 -tags devcert,nexbird -run 'TestRouteACL|TestFragment_RouteACL|TestNexBird' ./client/firewall/uspfilter
    if ($LASTEXITCODE) { throw 'Routing policy regression' }
    go vet -tags devcert,nexbird @packages ./client/firewall/uspfilter
    if ($LASTEXITCODE) { throw 'Windows vet failed' }
    if ($CrossPlatform) {
        $env:GOOS = 'linux'
        go build ./client/firewall/uspfilter/forwarder ./client/internal/updater
        if ($LASTEXITCODE) { throw 'Linux compatibility build failed' }
        # The proxy image builds with a restricted set of source directories.
        $deps = go list -mod=readonly -deps ./proxy/cmd/proxy
        if ($LASTEXITCODE -or ($deps -match '^github.com/netbirdio/netbird/nex/')) {
            throw 'Linux proxy must build without Windows gateway packages'
        }
    }
    if ($Race) {
        $env:GOOS, $env:CGO_ENABLED = 'windows', '1'
        go test -count=1 -race -tags devcert,nexbird @packages
        if ($LASTEXITCODE) { throw 'Windows race tests failed' }
    }
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $original
    Pop-Location
}
