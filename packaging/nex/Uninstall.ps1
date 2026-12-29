#Requires -Version 5.1
#Requires -RunAsAdministrator
param([switch]$RoutesWithdrawn)
. "$PSScriptRoot\Deployment.ps1"
if (!$RoutesWithdrawn) { throw 'Withdraw all protected routing assignments before restoring the official client' }
Assert-Deployment
foreach ($path in $data, $backup, "$backup\netbird.exe", "$backup\original.sha256", $settings) {
    Assert-LocalFile $path
}
Assert-Official "$backup\netbird.exe"
$original = [IO.File]::ReadAllText("$backup\original.sha256")
if ((Get-Digest "$backup\netbird.exe") -ne $original -or
    (Get-Digest $client) -ne (Get-Digest "$PSScriptRoot\netbird.exe") -or
    (Get-Digest $settings) -ne (Get-Digest "$PSScriptRoot\NexBird.Settings.exe")) {
    throw 'Binary drift detected. Leave PLC routes withdrawn and inspect manually.'
}
if (Test-Path -LiteralPath $link) {
    Assert-LocalFile $link
    if ((New-Object -ComObject WScript.Shell).CreateShortcut($link).TargetPath -ne $settings) {
        throw 'Shortcut was changed'
    }
}
Stop-Gateway
$operation = Start-Process -FilePath $settings -ArgumentList '--remove-owned' -Wait -PassThru -WindowStyle Hidden
if ($operation.ExitCode -ne 0) { throw 'Cannot confirm address cleanup. Service remains stopped.' }
Set-Client "$backup\netbird.exe" $original
if (Test-Path -LiteralPath $link) { Remove-Item -LiteralPath $link }
Remove-Item -LiteralPath $settings
Archive-Policy
Start-Gateway
Write-Output 'Restored official client. Keep PLC routes withdrawn.'
