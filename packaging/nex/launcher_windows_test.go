package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

// TestCleanup exercises the packaged functions in a disposable directory.
func TestCleanup(t *testing.T) {
	old := mode
	t.Cleanup(func() { mode = old })
	mode = "Uninstall"
	dir := t.TempDir()
	require.NoError(t, stage(dir))
	_, err := os.Stat(filepath.Join(dir, "netbird.exe"))
	require.ErrorIs(t, err, os.ErrNotExist)
	system, err := windows.GetSystemDirectory()
	require.NoError(t, err)
	const test = `
$ErrorActionPreference = 'Stop'
. .\Deployment.ps1
. .\Cleanup.ps1
$root = Join-Path (Get-Location).Path 'isolated'
[void][IO.Directory]::CreateDirectory("$root\backup\profiles\old")
[void][IO.Directory]::CreateDirectory("$root\logs")
foreach ($name in 'forwarding.json','logs\gateway.log.1','backup\profiles\old\profile.json','backup\netbird.exe') {
    [IO.File]::WriteAllText("$root\$name", 'fixture')
}
foreach ($extra in 'unknown.txt','owned-192.168.1.250-1000.json') {
    [IO.File]::WriteAllText("$root\$extra",'unknown')
    $blocked = $false
    try { Remove-Inventory $root } catch { $blocked = $true }
    if (!$blocked -or !(Test-Path "$root\forwarding.json") -or !(Test-Path "$root\$extra")) { throw 'unexpected deletion' }
    [IO.File]::Delete("$root\$extra")
}
Remove-Inventory $root
if (Test-Path $root) { throw 'residual files' }
`
	cmd := exec.Command(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", test)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, strings.TrimSpace(string(output)))
}

// TestProcessPolicy limits the installer exception to the implicit Windows default.
func TestProcessPolicy(t *testing.T) {
	args, err := selectPolicy("DefaultRestricted")
	require.NoError(t, err)
	require.Equal(t, []string{"-ExecutionPolicy", "RemoteSigned"}, args, "temporary child policy")
	args, err = selectPolicy("Inherit")
	require.NoError(t, err)
	require.Empty(t, args, "explicit policies must remain effective")
	_, err = selectPolicy("")
	require.Error(t, err)
}
