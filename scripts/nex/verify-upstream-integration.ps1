#Requires -Version 7.0
param(
    [ValidatePattern('^[a-f0-9]{40}$')]
    [string]$CandidateCommit = 'dbbf6a730b75af45b6b62b0805b5ed6b14f14048',
    [ValidatePattern('^[a-f0-9]{40}$')]
    [string]$ReviewedCommit,
    [switch]$CrossPlatform
)
$ErrorActionPreference = 'Stop'
$baseline = 'dbbf6a730b75af45b6b62b0805b5ed6b14f14048'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$worktree = Join-Path ([IO.Path]::GetTempPath()) ("nex-check-" + [guid]::NewGuid().ToString('N'))
$created = $false
Push-Location $root
try {
    $head = git rev-parse HEAD
    if ($LASTEXITCODE) { throw 'No local HEAD' }
    Write-Output "Committed customization $head | baseline $baseline | candidate $CandidateCommit"
    git merge-base --is-ancestor $baseline $head
    if ($LASTEXITCODE) { throw 'Customization does not include the recorded baseline' }
    git cat-file -e "$CandidateCommit^{commit}"
    if ($LASTEXITCODE) { throw 'Candidate missing. Run check-upstream.ps1 -Fetch first.' }
    $paths = git diff --name-status $baseline $CandidateCommit
    if ($LASTEXITCODE) { throw 'Cannot compare source trees' }
    if ($paths) {
        Write-Output 'Manual review required, including new routes, DNS, ACL and update paths'
        $paths
        git diff --no-ext-diff --no-textconv -U1 $baseline $CandidateCommit -- client/firewall/uspfilter client/internal/updater/supported_windows.go
        if ($LASTEXITCODE) { throw 'Cannot review hook changes' }
    }
    $merge = @(git merge-tree --write-tree $head $CandidateCommit)
    if ($LASTEXITCODE) {
        $merge
        throw 'Candidate not mergeable. Resolve in a separate integration branch.'
    }
    $tree = $merge[0]
    Write-Output "Proposed merged tree $tree"
    $forwarder = 'client/firewall/uspfilter/forwarder'
    $checks = @{
        "$forwarder/tcp.go" = @('f.determineDialAddr(id.LocalAddress)', 'f.egressesOverlay(dialIP)', 'f.gateway.Dial(f.ctx, "tcp", dialAddr)')
        "$forwarder/udp.go" = @('f.determineDialAddr(id.LocalAddress)', 'f.gateway.Dial(f.ctx, "udp", dstAddr)')
        "$forwarder/forwarder.go" = @('nex.New(ctx)', 'tcp.NewForwarder(s, receiveWindow, maxInFlight, f.handleTCP)', 'udp.NewForwarder(s, f.handleUDP)')
        'client/internal/updater/supported_windows.go' = @('return !nex.Industrial')
        'client/firewall/uspfilter/filter.go' = @('nex.Industrial && m.disableServerRoutes')
        'client/internal/nex/custom_windows.go' = @('binding.New(ctx)', 'const Industrial = true')
        'nex/binding/engine_test.go' = @('func TestTCPSource(', 'func TestUDPSourceAndRevocation(', 'func TestNoFallback(')
    }
    foreach ($path in $checks.Keys) {
        $source = git show "${tree}:$path"
        if ($LASTEXITCODE) { throw "Missing $path" }
        foreach ($needle in $checks[$path]) {
            $hits = @($source | Where-Object { $_.Trim().StartsWith('//') -eq $false -and $_.Contains($needle) })
            if ($hits.Count -ne 1) { throw "Review changed hook $path ($needle)" }
        }
    }
    # Check the whole filter for new host socket paths, not just the two hook files.
    $pattern = '\.(Dial|DialContext|DialTCP|DialUDP|ListenPacket|ListenUDP|Connect|Socket|NewForwarder)[[:space:]]*\('
    $calls = @(git grep -n -E $pattern $tree -- 'client/firewall/uspfilter/*.go' ':!*_test.go')
    if ($LASTEXITCODE) { throw 'Failed to inventory outbound calls' }
    $calls
    $known = @(
        'tcp.NewForwarder(s, receiveWindow, maxInFlight, f.handleTCP)',
        'udp.NewForwarder(s, f.handleUDP)',
        '(&net.Dialer{}).DialContext(f.ctx, "udp", net.JoinHostPort(dst.String(), "9"))',
        'lc.ListenPacket(ctx, network, addr)',
        'lc.ListenPacket(ctx, network, listenAddr)',
        'f.gateway.Dial(f.ctx, "tcp", dialAddr)',
        'f.gateway.Dial(f.ctx, "udp", dstAddr)'
    )
    foreach ($needle in $known) {
        if (@($calls | Where-Object { $_.EndsWith($needle) }).Count -ne 1) { throw "Changed or missing egress $needle" }
    }
    if ($calls.Count -ne $known.Count) { throw 'Unreviewed egress paths detected' }
    if (!$ReviewedCommit) {
        Write-Output 'Pending manual review. No candidate code executed.'
        return
    }
    if ($ReviewedCommit -ne $CandidateCommit) { throw 'Reviewed SHA does not match candidate' }
    if (Test-Path -LiteralPath $worktree) { throw 'Temporary worktree already exists' }
    git worktree add --detach $worktree $head
    if ($LASTEXITCODE) { throw 'Cannot create verification worktree' }
    $created = $true
    git -C $worktree read-tree -m -u HEAD $tree
    if ($LASTEXITCODE) { throw 'Cannot populate verification worktree' }
    $actual = git -C $worktree write-tree
    if ($LASTEXITCODE -or $actual -ne $tree) { throw 'Worktree differs from reviewed merge' }
    & "$worktree/scripts/nex/test.ps1" -CrossPlatform:$CrossPlatform
    & "$worktree/scripts/nex/build.ps1"
    Write-Output 'Hook checks, build and tests passed. Pending VM captures, upgrade and rollback verification.'
} finally {
    try {
        if ($created) {
            $resolved = (Resolve-Path -LiteralPath $worktree).Path
            if ($resolved -ne [IO.Path]::GetFullPath($worktree)) { throw 'Unexpected worktree path, refusing cleanup' }
            git worktree remove --force $resolved
            if ($LASTEXITCODE) { throw "Cannot remove verification worktree $resolved" }
        }
    } finally {
        Pop-Location
    }
}
