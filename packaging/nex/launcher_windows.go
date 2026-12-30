// NexBird setup stages only its embedded, build-pinned payload.
package main

import (
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

//go:embed *.ps1 forwarding.json
var scripts embed.FS

// The packaging script embeds the built executables with the installer.
var payload embed.FS
var mode, clientHash, settingsHash string

const installRoot = `C:\Program Files`

func message(text string, flags uint32) int32 {
	result, _ := windows.MessageBox(0, windows.StringToUTF16Ptr(strings.ReplaceAll(text, "\x00", "")), windows.StringToUTF16Ptr("NexBird"), flags)
	return result
}

func elevate() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("runas"), windows.StringToUTF16Ptr(exe), nil, windows.StringToUTF16Ptr(installRoot), windows.SW_SHOWNORMAL)
}

func verify() error {
	if mode != "Install" && mode != "Uninstall" {
		return errors.New("invalid installer mode")
	}
	for name, hash := range map[string]string{"netbird.exe": clientHash, "NexBird.Settings.exe": settingsHash} {
		if len(hash) != 64 {
			return errors.New("missing build hash")
		}
		if mode == "Install" {
			b, err := payload.ReadFile(name)
			if err != nil {
				return err
			}
			if fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
				return fmt.Errorf("invalid embedded file %s", name)
			}
		}
	}
	return nil
}

func stage(dir string) error {
	var sums strings.Builder
	for _, name := range []string{"Install.ps1", "Uninstall.ps1", "Deployment.ps1", "Cleanup.ps1", "forwarding.json", "netbird.exe", "NexBird.Settings.exe"} {
		var source fs.FS = scripts
		if filepath.Ext(name) == ".exe" {
			if mode == "Uninstall" {
				continue
			}
			source = payload
		}
		b, err := fs.ReadFile(source, name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			return err
		}
		actual, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if sha256.Sum256(actual) != sha256.Sum256(b) {
			return fmt.Errorf("staging verification: %s", name)
		}
		fmt.Fprintf(&sums, "%x  %s\r\n", sha256.Sum256(b), name)
	}
	return os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(sums.String()), 0600)
}

// Only opt in for the stock Windows client default. An explicit restriction
// in any scope is an administrator or operator decision.
func policyArgs(shell string) ([]string, error) {
	const query = `$ErrorActionPreference='Stop'; if ((Get-ExecutionPolicy) -eq 'Restricted' -and @(Get-ExecutionPolicy -List | Where-Object { $_.ExecutionPolicy -ne 'Undefined' }).Count -eq 0) { 'DefaultRestricted' } else { 'Inherit' }`
	cmd := exec.Command(filepath.Join(shell, "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", query)
	cmd.Dir = shell
	cmd.Env = append(os.Environ(), "PSModulePath="+filepath.Join(shell, "Modules"))
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return selectPolicy(strings.TrimSpace(string(out)))
}

func selectPolicy(state string) ([]string, error) {
	switch state {
	case "DefaultRestricted":
		return []string{"-ExecutionPolicy", "RemoteSigned"}, nil
	case "Inherit":
		return nil, nil
	default:
		return nil, errors.New("无法确认 Windows PowerShell 策略")
	}
}

func run() (err error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(installRoot, "NexBird-Setup-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if err := stage(dir); err != nil {
		return err
	}
	shell := filepath.Join(system, "WindowsPowerShell", "v1.0")
	policy, err := policyArgs(shell)
	if err != nil {
		return err
	}
	args := append([]string{"-NoLogo", "-NoProfile", "-NonInteractive"}, policy...)
	args = append(args, "-File", filepath.Join(dir, mode+".ps1"), "-RoutesWithdrawn")
	if mode == "Install" {
		args = append(args, "-ExternalUpdatesFrozen")
	}
	cmd := exec.Command(filepath.Join(shell, "powershell.exe"), args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PSModulePath="+filepath.Join(shell, "Modules"), "NEX_CLIENT_HASH="+clientHash, "NEX_SETTINGS_HASH="+settingsHash)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w\n%s", err, output)
	}
	return nil
}

func launch() error {
	if err := verify(); err != nil {
		return err
	}
	if len(os.Args) > 1 {
		if len(os.Args) == 2 && os.Args[1] == "--verify" {
			return nil
		}
		return errors.New("unsupported argument")
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		return elevate()
	}
	prompt := "安装或更新 NexBird 工业网关？\n\n已撤销 PLC 资源授权、暂停外部更新并退出托盘？操作会短暂断开 VPN。首次安装默认暂停，升级保留已有配置。"
	if mode == "Uninstall" {
		prompt = "卸载 NexBird 并恢复官方 NetBird？\n\n请先撤销 PLC 资源授权、退出托盘和设置窗口。此操作会中断 VPN、清理自建辅助 IP、NexBird 配置、日志及安装备份。保留官方账户和原网卡。"
	}
	const idYes = 6
	if message(prompt, windows.MB_YESNO|windows.MB_DEFBUTTON2|windows.MB_ICONWARNING) != idYes {
		return nil
	}
	if err := run(); err != nil {
		return err
	}
	if mode == "Uninstall" {
		message("已清理 NexBird 并恢复官方客户端。请保持 PLC 资源授权关闭。", windows.MB_ICONINFORMATION)
		return nil
	}
	cmd := exec.Command(filepath.Join(installRoot, "NetBird", "NexBird.Settings.exe"))
	cmd.Dir = filepath.Dir(cmd.Path)
	return cmd.Start()
}

func main() {
	if err := launch(); err != nil {
		if len(os.Args) == 1 {
			message("操作未完成，请保持 PLC 授权关闭。\n"+err.Error(), windows.MB_ICONERROR)
		}
		os.Exit(1)
	}
}
