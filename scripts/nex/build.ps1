#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
Push-Location "$PSScriptRoot\..\.."
$original = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED
try {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = 'windows', 'amd64', '0'
    $out = 'artifacts/nex/windows-amd64'
    New-Item -ItemType Directory -Force $out | Out-Null
    $commit = git rev-parse HEAD
    if ($LASTEXITCODE) { throw 'Unknown build commit' }
    $dirty = git status --porcelain -- . ':!artifacts'
    if ($LASTEXITCODE) { throw 'Unknown working tree' }
    $upstream = '0.86.1'
    $ld = "-s -w -X github.com/netbirdio/netbird/version.version=$upstream -X main.commit=$commit"
    go build -mod=readonly -tags nexbird -trimpath -ldflags $ld -o "$out/netbird.exe" ./client
    if ($LASTEXITCODE) { throw 'Client build failed' }
    go build -mod=readonly -tags nexbird -trimpath -ldflags "$ld -H=windowsgui" -o "$out/NexBird.Settings.exe" ./nex/settings
    if ($LASTEXITCODE) { throw 'Settings build failed' }

    if ($IsWindows -and (& "$out/netbird.exe" version) -ne $upstream) { throw 'Wrong client version' }
    # Collect the same root license terms as release_files/collect-licenses.sh.
    $format = '{{with .Module}}{{if .Replace}}{{with .Replace}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{else}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}'
    $modules = go list -mod=readonly -tags nexbird -deps -f $format ./client ./nex/settings
    if ($LASTEXITCODE) { throw 'Cannot enumerate linked dependencies' }
    $goRoot = go env GOROOT
    $terms = "$out/THIRD-PARTY.txt"
    "Go $(go env GOVERSION)" | Set-Content $terms
    foreach ($name in 'LICENSE','PATENTS') { Get-Content -Raw "$goRoot/$name" | Add-Content $terms }
    foreach ($module in ($modules | Sort-Object -Unique)) {
        $path, $version, $dir = $module.Split('|')
        if (!$path -or $path -eq 'github.com/netbirdio/netbird') { continue }
        if (!$version -or !$dir) { throw "Unresolved module $path" }
        $licenses = Get-ChildItem -LiteralPath $dir -File | Where-Object Name -Match '^(LICEN[CS]E|COPYING|NOTICE|PATENTS)'
        if (!$licenses) { throw "Missing license for $path" }
        foreach ($file in $licenses) {
            "----- $path $version $($file.Name) -----" | Add-Content $terms
            Get-Content -LiteralPath $file.FullName -Raw | Add-Content $terms
        }
    }
    @{
        upstream = $upstream
        version = "$upstream-nex.1"
        commit = $commit
        dirty = [bool]$dirty
        built_utc = [DateTime]::UtcNow.ToString('o')
        go = go env GOVERSION
        target = 'windows/amd64'
        tags = 'nexbird'
        signed = $false
    } | ConvertTo-Json | Set-Content "$out/BUILD-INFO.json"
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $original
    Pop-Location
}

