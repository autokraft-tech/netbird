#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
& "$PSScriptRoot/build.ps1"
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$out = "$root/artifacts/nex/windows-amd64"
Copy-Item "$root/LICENSE", "$root/packaging/nex/*.ps1", "$root/packaging/nex/forwarding.json" -Destination $out
foreach ($guide in 'windows-installation','rollback','upgrade','configuration','troubleshooting','lab-validation','delivery') {
    Copy-Item "$root/docs/nex/$guide.md" -Destination $out
}
$names = 'netbird.exe','NexBird.Settings.exe','BUILD-INFO.json','THIRD-PARTY.txt','LICENSE',
    'NexBird.Install.exe','NexBird.Uninstall.exe','Install.ps1','Uninstall.ps1','Deployment.ps1','Cleanup.ps1','forwarding.json','windows-installation.md','rollback.md','upgrade.md','configuration.md','troubleshooting.md','lab-validation.md','delivery.md'
$files = foreach ($name in $names) { Join-Path $out $name }
$hashes = foreach ($path in $files) {
    $item = Get-FileHash -LiteralPath $path
    '{0}  {1}' -f $item.Hash.ToLowerInvariant(), [IO.Path]::GetFileName($path)
}
$hashes | Set-Content "$out/SHA256SUMS" -Encoding ascii
& "$PSScriptRoot/verify.ps1" -Directory $out
foreach ($name in 'NexBird.Install.exe','NexBird.Uninstall.exe') {
    $operation = Start-Process -FilePath "$out/$name" -ArgumentList '--verify' -WindowStyle Hidden -Wait -PassThru
    if ($operation.ExitCode -ne 0) { throw "Invalid embedded payload $name" }
}
$zip = "$root/artifacts/nex/NexBird-0.86.1-nex.2-windows-amd64-UNSIGNED.zip"
Compress-Archive -LiteralPath ($files + "$out/SHA256SUMS") -DestinationPath $zip -Force
Get-FileHash -LiteralPath $zip | Format-List
