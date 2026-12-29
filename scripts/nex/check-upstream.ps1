#Requires -Version 7.0
param([switch]$Fetch)
$ErrorActionPreference = 'Stop'
$repo = 'https://github.com/netbirdio/netbird.git'
$baseline = 'dbbf6a730b75af45b6b62b0805b5ed6b14f14048'
Push-Location "$PSScriptRoot/../.."
try {
    $refs = git ls-remote --tags $repo 'v*'
    if ($LASTEXITCODE) { throw 'Official tags unavailable' }
    $tags = @{}
    foreach ($line in $refs) {
        if ($line -match '^([0-9a-f]{40})\s+refs/tags/(v\d+\.\d+\.\d+)(\^\{\})?$') {
            if ($Matches[3] -or !$tags.ContainsKey($Matches[2])) {
                $tags[$Matches[2]] = $Matches[1]
            }
        }
    }
    if ($tags['v0.86.1'] -ne $baseline) { throw 'Baseline tag changed or missing' }
    $release = Invoke-RestMethod -TimeoutSec 30 'https://api.github.com/repos/netbirdio/netbird/releases/latest'
    $latest = $release.tag_name
    if ($release.draft -or $release.prerelease -or !$tags.ContainsKey($latest)) {
        throw 'Latest published release does not match a stable official tag'
    }
    $candidate = $tags[$latest]
    if ($Fetch) {
        git fetch --no-tags --no-write-fetch-head --no-recurse-submodules $repo "refs/tags/$latest"
        if ($LASTEXITCODE) { throw 'Could not fetch release' }
        git cat-file -e "$candidate^{commit}"
        if ($LASTEXITCODE) { throw 'Release moved during fetch' }
    }
    [pscustomobject]@{
        Baseline = 'v0.86.1'
        BaselineCommit = $baseline
        LatestStableTag = $latest
        Release = $release.html_url
        CandidateCommit = $candidate
        Changed = $candidate -ne $baseline
        Fetched = [bool]$Fetch
    }
} finally {
    Pop-Location
}
