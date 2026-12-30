#Requires -Version 7.0
param([string]$Directory = "$PSScriptRoot/../../artifacts/nex/windows-amd64")
$ErrorActionPreference = 'Stop'
$required = 'netbird.exe','NexBird.Settings.exe','BUILD-INFO.json','THIRD-PARTY.txt','LICENSE',
    'NexBird.Install.exe','NexBird.Uninstall.exe','Install.ps1','Uninstall.ps1','Deployment.ps1','Cleanup.ps1','forwarding.json','windows-installation.md','rollback.md','upgrade.md','configuration.md','troubleshooting.md','lab-validation.md','delivery.md'
$seen = @()
foreach ($line in (Get-Content -LiteralPath "$Directory/SHA256SUMS")) {
    if ($line -notmatch '^([0-9a-f]{64})  ([\w.-]+)$') { throw "Invalid checksum record" }
    $name, $expected = $Matches[2], $Matches[1]
    if ($name -notin $required -or $name -in $seen) { throw "Unexpected checksum entry $name" }
    if ((Get-FileHash -LiteralPath "$Directory/$name").Hash -ne $expected) { throw "Checksum failed for $name" }
    $seen += $name
}
if ($seen.Count -ne $required.Count) { throw 'Incomplete package' }
$info = Get-Content -LiteralPath "$Directory/BUILD-INFO.json" -Raw | ConvertFrom-Json
if ($info.version -ne '0.86.1-nex.2' -or $info.signed -ne $false) { throw 'Wrong release' }
$policy = Get-Content -LiteralPath "$Directory/forwarding.json" -Raw | ConvertFrom-Json
if ($policy.enabled -ne $false -or $policy.schema_version -ne 1 -or $policy.rules.Count) { throw 'Unsafe initial policy' }
foreach ($name in 'netbird.exe', 'NexBird.Settings.exe','NexBird.Install.exe','NexBird.Uninstall.exe') {
    $meta = (go version -m "$Directory/$name") -join " "
    if ($LASTEXITCODE -or $meta -notmatch 'GOOS=windows' -or $meta -notmatch 'GOARCH=amd64' -or $meta -notmatch '-tags=nexbird') { throw "Wrong build target $name" }
}
foreach ($name in ($required | Where-Object { $_.EndsWith('.ps1') })) {
    $parseErrors = $null
    [void][Management.Automation.Language.Parser]::ParseFile((Resolve-Path "$Directory/$name").Path,[ref]$null,[ref]$parseErrors)
    if ($parseErrors) { throw $parseErrors }
}
"Verified $($seen.Count) files including Windows amd64 build tags and disabled default."
