# Inventory only files owned by a verified NexBird installation. Do not follow links.
function Get-OwnedItems([string]$Root, [string]$Relative = '') {
    $folder = if ($Relative) { Join-Path $Root $Relative } else { $Root }
    Assert-LocalFile $folder
    foreach ($item in Get-ChildItem -LiteralPath $folder -Force) {
        Assert-LocalFile $item.FullName
        $key = $item.FullName.Substring($Root.Length + 1)
        if ($item.PSIsContainer) {
            if ($key -notin 'logs','backup','backup\profiles' -and
                !$key.StartsWith('backup\profiles\', [StringComparison]::OrdinalIgnoreCase)) {
                throw "Unexpected directory retained: $key"
            }
            Get-OwnedItems $Root $key
        } elseif ($key -notin 'client.sha256','gateway.lock','status.json','status.json.tmp',
                'forwarding.json','forwarding.json.sha256','previous.json','previous.json.sha256',
                'logs\gateway.log','logs\gateway.log.1','backup\netbird.exe','backup\original.sha256' -and
                $key -notmatch '^owned-[0-9.]+-[0-9]+\.json$' -and
                $key -notmatch '^backup\\profiles\\.+\.json$') {
            throw "Unexpected file retained: $key"
        }
        $item
    }
}

function Remove-GatewayData {
    $expected = 'C:\ProgramData\NexBird'
    if ($data -ne $expected -or (Resolve-Path -LiteralPath $data).Path -ne $expected) {
        throw 'Unexpected data location'
    }
    Remove-Inventory $expected
}

function Remove-Inventory([string]$Root) {
    $items = @(Get-OwnedItems $Root)
    if ($items | Where-Object { $_.Name -like 'owned-*.json' }) {
        throw 'Unresolved address ownership. Keeping backup.'
    }
    foreach ($item in $items) {
        if ($item.PSIsContainer) {
            [IO.Directory]::Delete($item.FullName, $false)
        } else {
            [IO.File]::Delete($item.FullName)
        }
    }
    [IO.Directory]::Delete($Root, $false)
}
