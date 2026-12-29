#Requires -Version 5.1
#Requires -RunAsAdministrator
param([switch]$RoutesWithdrawn, [switch]$ExternalUpdatesFrozen)
. "$PSScriptRoot\Deployment.ps1"
if (!$RoutesWithdrawn -or !$ExternalUpdatesFrozen) {
    throw 'Withdraw PLC routes and suspend external NetBird deployment before migrating'
}
Assert-Deployment
if (Test-Path -LiteralPath $data) {
    Update-Legacy
    Write-Output 'Updated with existing policy and original backup intact.'
    return
}
Assert-Official $client
Assert-Official "$bin\netbird-ui.exe"
foreach ($path in $data, $settings, $link) {
    if (Test-Path -LiteralPath $path) { throw "Refusing to overwrite $path" }
}
if ((Get-Service -Name NetBird).Status -ne 'Running') { throw 'Expected a running official service' }
$original = Get-Digest $client
$custom = Get-Digest "$PSScriptRoot\netbird.exe"
$ui = Get-Digest "$PSScriptRoot\NexBird.Settings.exe"
$stage = Join-Path $bin ([IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Path $stage | Out-Null
Set-PolicyPermissions $stage
[void][IO.Directory]::CreateDirectory("$stage\backup")
Set-PolicyPermissions "$stage\backup" -Private
[void][IO.Directory]::CreateDirectory("$stage\logs")
[IO.File]::Copy("$PSScriptRoot\forwarding.json","$stage\forwarding.json")
[IO.File]::WriteAllText("$stage\forwarding.json.sha256", (Get-Digest "$stage\forwarding.json"))
[IO.File]::WriteAllText("$stage\client.sha256", $custom)
foreach ($name in 'forwarding.json','forwarding.json.sha256','client.sha256','logs') {
    Set-AdminOwner "$stage\$name"
}
# Publish only into an absent directory. Never trust a pre-existing ProgramData tree.
[IO.Directory]::Move($stage, $data)
$created = $false
$linked = $false
try {
    Stop-Gateway
    [IO.File]::Copy($client, "$backup\netbird.exe")
    if ((Get-Digest "$backup\netbird.exe") -ne $original) { throw 'Official client changed' }
    [IO.File]::WriteAllText("$backup\original.sha256", $original)
    [void][IO.Directory]::CreateDirectory("$backup\profiles")
    Save-ProfileFiles $officialData "$backup\profiles"
    [IO.File]::Copy("$PSScriptRoot\NexBird.Settings.exe", $settings)
    $created = $true
    if ((Get-Digest $settings) -ne $ui) { throw 'Settings integrity check failed' }
    Set-Client "$PSScriptRoot\netbird.exe" $custom
    $shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut($link)
    $shortcut.TargetPath = $settings
    $shortcut.WorkingDirectory = $bin
    $shortcut.Save()
    $linked = $true
    Start-Gateway
    Write-Output 'Installed in paused mode. Configure and verify before restoring routes.'
} catch {
    $failure = $_
    if ((Get-Service -Name NetBird).Status -ne 'Stopped') { Stop-Gateway }
    if ((Get-Digest $client) -ne $original) { Set-Client "$backup\netbird.exe" $original }
    if ($linked) { Remove-Item -LiteralPath $link }
    if ($created) { Remove-Item -LiteralPath $settings }
    Archive-Policy
    Start-Gateway
    throw $failure
}
