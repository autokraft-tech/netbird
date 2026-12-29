package main

import (
	"errors"
	"os"
	"strconv"

	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

type testService struct {
	state                 svc.State
	events                []string
	stopError, startError error
}

// Query reports the simulated Windows service state.
func (s *testService) Query() (svc.Status, error) {
	return svc.Status{State: s.state}, nil
}

// Control records stop attempts without contacting the SCM.
func (s *testService) Control(cmd svc.Cmd) (svc.Status, error) {
	if cmd != svc.Stop {
		return svc.Status{}, errors.New("unexpected command")
	}
	s.events = append(s.events, "stop")
	if s.stopError != nil {
		return svc.Status{}, s.stopError
	}
	s.state = svc.Stopped
	return s.Query()
}

// Start records restart attempts.
func (s *testService) Start(...string) error {
	s.events = append(s.events, "start")
	if s.startError != nil {
		return s.startError
	}
	s.state = svc.Running
	return nil
}

// TestOffline verifies the order of service and policy changes.
func TestOffline(t *testing.T) {
	failure := errors.New("failure")
	for _, tc := range []struct {
		name               string
		state              svc.State
		remove             bool
		stop, write, start error
		want               []string
		success            bool
	}{
		{"apply", svc.Running, false, nil, nil, nil, []string{"stop", "write", "start"}, true},
		{"stopped", svc.Stopped, false, nil, nil, nil, []string{"write"}, true},
		{"pending", svc.StartPending, false, nil, nil, nil, nil, false},
		{"uninstall refusal", svc.Running, true, nil, nil, nil, nil, false},
		{"uninstall", svc.Stopped, true, nil, nil, nil, []string{"write"}, true},
		{"stop denied", svc.Running, false, failure, nil, nil, []string{"stop"}, false},
		{"write failed", svc.Running, false, nil, failure, nil, []string{"stop", "write", "start"}, false},
		{"restart failed", svc.Running, false, nil, nil, failure, []string{"stop", "write", "start"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &testService{state: tc.state, stopError: tc.stop, startError: tc.start}
			err := offline(s, tc.remove, func() error {
				require.Equal(t, svc.Stopped, s.state, "network writes require an offline gateway")
				s.events = append(s.events, "write")
				return tc.write
			})
			if tc.success {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
			assert.Equal(t, tc.want, s.events, "unexpected service or network operation")
		})
	}
}

// TestForm exercises the embedded Windows UI without opening a window or contacting a service.
func TestForm(t *testing.T) {
	script := strings.ReplaceAll(form, "\r\n", "\n")
	body, _, found := strings.Cut(script, "\nRead-Status\n[void]$window.ShowDialog()")
	require.True(t, found, "form initialization must be separate from real service access")
	const exercise = `
function Invoke-Gateway {
    [pscustomobject]@{
        Version='test'; Admin=$false; Service='运行中'; VPN='Connected'; State='Healthy'
        Config=@{rules=@()}
        Adapters=@(@{
            Name='Ethernet 2'; ID='{A123}'; Index=5; Up=$true; DHCP=$false; MAC='00:11:22:33:44:55'
            Addresses=@(@{IP='192.168.1.2';PrefixLength=24;Manual=$true;State='Preferred';SkipAsSource=$false})
        })
    }
}
Read-Status
if ($apply.Enabled -or $pause.Enabled -or $restore.Enabled) { throw 'read-only controls enabled' }
if (!$manage.Checked -or !$tcp.Checked -or !$udp.Checked) { throw 'unsafe first-run defaults' }
if ($strict.Enabled -or !$strict.Checked) { throw 'strict mode is mutable' }
if ($adapter.SelectedIndex -ne 0 -or $dst.Text -ne '192.168.1.1/32' -or $src.Text -ne '192.168.1.250') {throw 'default selection failed'}
if ($addresses.Text -notmatch '255\.255\.255\.0') { throw 'missing mask' }
$script:rule.name = '中文 PLC $(throw "unexpected evaluation")'
$src.Text = '192.168.1.250'
$dst.Text = '192.168.1.0/24'
$udp.Checked = $false
$r = (Get-Draft).rules[0]
if ($r.name -ne $script:rule.name -or $r.interface_id -ne '{A123}' -or $r.protocols.Count -ne 1 -or $r.protocols[0] -ne 'tcp') { throw 'rule corrupted' }
$script:diag.Config.rules = @($r,$r)
$refused = $false
try { Get-Draft } catch { $refused = $true }
if (!$refused) { throw 'multi-rule configuration would be overwritten' }
$window.Dispose()
`
	require.NoError(t, runForm(body+exercise), "PowerShell/WinForms offline smoke test")
}

// TestDialogVisibility checks the first top-level window in the child process.
func TestDialogVisibility(t *testing.T) {
	// Inspect the native window from the same session without compiling C# in
	// the service account's temporary directory.
	if value := os.Getenv("NEX_TEST_HWND"); value != "" {
		hwnd, err := strconv.ParseUint(value, 10, strconv.IntSize)
		require.NoError(t, err)
		visible := windows.NewLazySystemDLL("user32.dll").NewProc("IsWindowVisible")
		result, _, _ := visible.Call(uintptr(hwnd))
		require.NotZero(t, result, "the first native window is hidden")
		return
	}
	const probe = `
Add-Type -AssemblyName System.Windows.Forms
function Test-Window {
    $env:NEX_TEST_HWND = $dialog.Handle.ToInt64().ToString()
    & $env:NEX_SETTINGS '-test.run=^TestDialogVisibility$' | Out-Null
    return ($LASTEXITCODE -eq 0)
}
$dialog = [Windows.Forms.Form]::new()
$dialog.Text = "NexBird test"
$dialog.StartPosition = 'Manual'
$dialog.Location = [Drawing.Point]::new(-30000,-30000)
`
	// Session zero has no user desktop. Verify the launch flags and real
	// offscreen painting there, and exercise that path on desktop runs too.
	const render = `
$dialog.BackColor = [Drawing.Color]::Orange
$bitmap = [Drawing.Bitmap]::new($dialog.Width, $dialog.Height)
try {
    $dialog.DrawToBitmap($bitmap, [Drawing.Rectangle]::new(0,0,$dialog.Width,$dialog.Height))
    if (!$dialog.IsHandleCreated -or $bitmap.GetPixel(100,100).ToArgb() -ne $dialog.BackColor.ToArgb()) {
        throw 'The window did not render'
    }
} finally {
    $bitmap.Dispose()
    $dialog.Dispose()
}
`
	cmd, err := formCommand(probe + render)
	require.NoError(t, err)
	require.NotNil(t, cmd.SysProcAttr)
	require.False(t, cmd.SysProcAttr.HideWindow, "SW_HIDE suppresses the first window")
	require.NotZero(t, cmd.SysProcAttr.CreationFlags&windows.CREATE_NO_WINDOW, "suppress only the console")
	require.NoError(t, cmd.Run(), "render a native form offscreen")
	var session uint32
	require.NoError(t, windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session))
	if session == 0 {
		t.Log("Service session verified startup and rendering. Native visibility requires a desktop.")
		return
	}

	const modeless = `
$dialog.Show()
[Windows.Forms.Application]::DoEvents()
$script:visible = Test-Window
$dialog.Close()
`
	const desktop = `
$timer = [Windows.Forms.Timer]::new()
$timer.Interval = 100
$timer.Add_Tick({
    $timer.Stop()
    $script:visible = Test-Window
    $dialog.Close()
})
$timer.Start()
[void]$dialog.ShowDialog()
$timer.Dispose()
`
	const check = `
$dialog.Dispose()
if (!$script:visible) { throw 'The first dialog was hidden' }
`
	require.NoError(t, runForm(probe+modeless+check), "Windows must show the first top-level window")
	require.NoError(t, runForm(probe+desktop+check), "Windows must show the first dialog on its window station")
}
