# Shared, elevated deployment functions. Run from an authenticated administrator-only folder.
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$bin = 'C:\Program Files\NetBird'
$officialData = 'C:\ProgramData\NetBird'
$data = 'C:\ProgramData\NexBird'
$backup = "$data\backup"
$client = "$bin\netbird.exe"
$settings = "$bin\NexBird.Settings.exe"
$link = 'C:\ProgramData\Microsoft\Windows\Start Menu\Programs\NexBird Settings.lnk'

function Get-Digest([string]$Path) {
    (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
}

function Assert-LocalFile([string]$Path) {
    $item = Get-Item -LiteralPath $Path -Force
    if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Reparse point: $Path" }
}

function Assert-Deployment {
    if (![Environment]::Is64BitProcess -or $env:PROCESSOR_ARCHITECTURE -ne 'AMD64' -or $env:ProgramData -ne 'C:\ProgramData') {
        throw 'Requires 64-bit Windows PowerShell on a standard amd64 host'
    }
    foreach ($path in $bin, $officialData, $client, "$bin\netbird-ui.exe", "$bin\wintun.dll") {
        Assert-LocalFile $path
    }
    $svc = Get-CimInstance Win32_Service -Filter "Name='NetBird'"
    if ($svc.StartName -ne 'LocalSystem' -or $svc.StartMode -ne 'Auto' -or
        $svc.PathName -notmatch '^"C:\\Program Files\\NetBird\\netbird\.exe"\s+service\s+run(\s|$)') {
        throw 'Unexpected service configuration'
    }
    if (Get-Process -Name netbird-ui, NexBird.Settings, updater -ErrorAction SilentlyContinue) {
        throw 'Close all NetBird windows and wait for all updaters to exit'
    }
    $records = Get-Content -LiteralPath "$PSScriptRoot\SHA256SUMS"
    foreach ($file in 'netbird.exe','NexBird.Settings.exe','forwarding.json','Deployment.ps1','Install.ps1','Uninstall.ps1') {
        Assert-LocalFile "$PSScriptRoot\$file"
        if ("$(Get-Digest "$PSScriptRoot\$file")  $file" -notin $records) { throw "Changed package file $file" }
    }
}

function Assert-Official([string]$Path) {
    $sig = Get-AuthenticodeSignature -LiteralPath $Path
    $version = (Get-Item -LiteralPath $Path).VersionInfo.FileVersion
    if ($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch '\bNetBird\b' -or $version -notmatch '^0\.86\.1(\.0)?$') {
        throw "Expected signed NetBird 0.86.1 at $Path"
    }
}

function Set-PolicyPermissions([string]$Path, [switch]$Private) {
    $acl = Get-Acl -LiteralPath $Path
    $sddl = 'O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)'
    if (!$Private) { $sddl += '(A;OICI;0x1200a9;;;BU)' }
    $acl.SetSecurityDescriptorSddlForm($sddl)
    Set-Acl -LiteralPath $Path -AclObject $acl
}

function Set-AdminOwner([string]$Path) {
    $acl = Get-Acl -LiteralPath $Path
    $acl.SetOwner([Security.Principal.SecurityIdentifier]::new('S-1-5-32-544'))
    Set-Acl -LiteralPath $Path -AclObject $acl
}

function Stop-Gateway {
    Stop-Service -Name NetBird
    (Get-Service -Name NetBird).WaitForStatus('Stopped', [TimeSpan]::FromSeconds(60))
}

function Start-Gateway {
    Start-Service -Name NetBird
    (Get-Service -Name NetBird).WaitForStatus('Running', [TimeSpan]::FromSeconds(60))
}

function Set-Client([string]$Source, [string]$Expected) {
    $stage = Join-Path $bin ([IO.Path]::GetRandomFileName())
    [IO.File]::Copy($Source, $stage)
    try {
        if ((Get-Digest $stage) -ne $Expected) { throw 'Staged file changed' }
        [IO.File]::Replace($stage, $client, "$stage.old")
    } finally {
        if (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage }
        if (Test-Path -LiteralPath "$stage.old") { Remove-Item -LiteralPath "$stage.old" }
    }
}

function Save-ProfileFiles([string]$Source, [string]$Target) {
    foreach ($item in (Get-ChildItem -LiteralPath $Source -Force)) {
        Assert-LocalFile $item.FullName
        if ($item.PSIsContainer) {
            $next = Join-Path $Target $item.Name
            [void][IO.Directory]::CreateDirectory($next)
            Save-ProfileFiles $item.FullName $next
        } elseif ($item.Extension -eq '.json') {
            [IO.File]::Copy($item.FullName, (Join-Path $Target $item.Name))
        }
    }
}

function Archive-Policy {
    $archive = "$data-archive-$([Guid]::NewGuid().ToString('N'))"
    [IO.Directory]::Move($data, $archive)
    Write-Output "Protected backup retained at $archive"
}
