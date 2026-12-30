#Requires -Version 5.1
#Requires -RunAsAdministrator
param([switch]$RoutesWithdrawn)
. "$PSScriptRoot\Deployment.ps1"
if (!$RoutesWithdrawn) { throw 'Withdraw all protected routing assignments before restoring the official client' }
Assert-Deployment -Uninstall
. "$PSScriptRoot\Cleanup.ps1"
Assert-Installation
$original = [IO.File]::ReadAllText("$backup\original.sha256")
$expectedClient = $env:NEX_CLIENT_HASH
$expectedSettings = $env:NEX_SETTINGS_HASH
if (Test-Path -LiteralPath "$PSScriptRoot\netbird.exe") {
    $expectedClient = Get-Digest "$PSScriptRoot\netbird.exe"
    $expectedSettings = Get-Digest "$PSScriptRoot\NexBird.Settings.exe"
}
if (!(Test-LegacyPair) -and (
    (Get-Digest $client) -ne $expectedClient -or
    (Get-Digest $settings) -ne $expectedSettings)) {
    throw 'Binary drift detected. Leave PLC routes withdrawn and inspect manually.'
}
$null = @(Get-OwnedItems $data)
if ((Get-Service NetBird).Status -ne 'Stopped') { Stop-Gateway }
$operation = Start-Process -FilePath $settings -ArgumentList '--remove-owned' -Wait -PassThru -WindowStyle Hidden
if ($operation.ExitCode -ne 0) { throw 'Cannot confirm address cleanup. Service remains stopped.' }
Set-Client "$backup\netbird.exe" $original
if ((Get-Digest $client) -ne $original) { throw 'Restored client integrity check failed' }
Start-Gateway
if (Test-Path -LiteralPath $link) { Remove-Item -LiteralPath $link }
Remove-Item -LiteralPath $settings
Remove-GatewayData
foreach ($path in $data, $link, $settings) {
    if (Test-Path -LiteralPath $path) { throw "Residual item: $path" }
}
Write-Output 'Restored official client. Keep PLC routes withdrawn.'
