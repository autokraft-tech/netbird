package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"

	"github.com/netbirdio/netbird/nex/config"
	"github.com/netbirdio/netbird/nex/network"
)

//go:embed settings.ps1
var form string

var version = "0.86.1-nex.2"
var commit = "development"

type report struct {
	InternetRoutes []network.Exit
	RouteWarning   string
	Version        string
	Commit         string
	Matches        []string
	Admin          bool
	Service, VPN   string
	State, Error   string
	Config         config.Config
	Adapters       []network.Adapter
	LastError      string
	Modified       time.Time
}

func (r *report) checkClient() error {
	if err := config.CheckDir(); err != nil {
		return err
	}
	s, err := openService(false)
	if err != nil {
		return err
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil {
		return err
	}
	switch st.State {
	case svc.Running:
		r.Service = "运行中"
	case svc.Stopped:
		r.Service = "已停止"
	default:
		r.Service = "切换中"
	}
	if err := verifyClient(s); err != nil {
		return err
	}
	if st.State != svc.Running {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, clientPath, "status", "--json")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	buf, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("查询 VPN 状态: %w", err)
	}
	var status struct{ DaemonStatus string }
	if err := json.Unmarshal(buf, &status); err != nil {
		return err
	}
	r.VPN = status.DaemonStatus
	return nil
}

func (r *report) inspectRoutes() {
	for _, rule := range r.Config.Rules {
		if !rule.Enabled {
			continue
		}
		dst, err := netip.ParseAddr(rule.Destination)
		if err != nil {
			prefix, err := netip.ParsePrefix(rule.Destination)
			if err != nil {
				r.State, r.Error = "ConfigurationError", err.Error()
				return
			}
			dst = prefix.Masked().Addr()
			if prefix.Bits() < 31 {
				dst = dst.Next()
			}
		}
		dst = dst.Unmap()
		for _, proto := range rule.Protocols {
			matched, ok := r.Config.Match(dst, proto)
			if ok {
				r.Matches = append(r.Matches, fmt.Sprintf("%s %s → %s (%s)", proto, dst, matched.Name, matched.SourceIP))
			}
		}
		if _, err := network.Check(rule, dst); err != nil {
			r.State, r.Error = "Blocked", fmt.Sprintf("%s: %v", rule.Name, err)
		}
	}
}

func diagnose() report {
	r := report{Version: version, Commit: commit, Admin: windows.GetCurrentProcessToken().IsElevated(), Service: "未知", VPN: "未知", State: "ConfigurationError"}
	var listErr, loadErr error
	r.Adapters, listErr = network.List()
	r.Config, loadErr = config.Load()
	var err error
	r.InternetRoutes, err = network.InternetRoutes()
	if err != nil {
		r.RouteWarning = err.Error()
	} else if len(r.InternetRoutes) == 0 {
		r.RouteWarning = "未发现 IPv4 默认出口，请检查 WAN 网卡"
	}
	for _, exit := range r.InternetRoutes {
		for _, a := range r.Adapters {
			if a.Index != exit.Index {
				continue
			}
			for _, rule := range r.Config.Rules {
				if rule.Enabled && strings.EqualFold(strings.Trim(a.ID, "{}"), strings.Trim(rule.InterfaceID, "{}")) {
					r.RouteWarning = fmt.Sprintf("PLC 网卡 %s 同时存在 %s 出口路由，请检查默认网关", a.Name, exit.Prefix)
				}
			}
		}
	}
	if err := errors.Join(listErr, loadErr, r.checkClient()); err != nil {
		r.Error = err.Error()
		return r
	}
	r.State = "Disabled"
	if r.Config.Enabled {
		r.State = "Initializing"
		r.inspectRoutes()
	}
	path := filepath.Join(config.Dir, "status.json")
	var last struct{ State, Error string }
	if buf, err := os.ReadFile(path); err == nil && json.Unmarshal(buf, &last) == nil {
		r.LastError = last.Error
		if fi, err := os.Stat(path); err == nil {
			r.Modified = fi.ModTime()
			cfg, err := os.Stat(filepath.Join(config.Dir, "forwarding.json"))
			if err == nil && !r.Modified.Before(cfg.ModTime()) && r.State == "Initializing" && r.Service == "运行中" && last.State != "" {
				r.State = last.State
			}
		}
	}
	return r
}

func runForm(script string) error {
	cmd, err := formCommand(script)
	if err != nil {
		return err
	}
	return cmd.Run()
}

func formCommand(script string) (*exec.Cmd, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	shell := filepath.Join(system, "WindowsPowerShell", "v1.0")
	const bootstrap = "$ErrorActionPreference='Stop';$env:PSModulePath=[IO.Path]::Combine($PSHOME,'Modules');$reader=[IO.StreamReader]::new([Console]::OpenStandardInput(),[Text.Encoding]::UTF8); & ([scriptblock]::Create($reader.ReadToEnd()))"
	cmd := exec.Command(filepath.Join(shell, "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", bootstrap)
	cmd.Stdin = strings.NewReader(script)
	cmd.Dir = system
	cmd.Env = append(os.Environ(), "PSModulePath="+filepath.Join(shell, "Modules"), "NEX_SETTINGS="+self)
	// SW_HIDE also hides the first WinForms dialog. Suppress only the console.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.Stderr = os.Stderr
	return cmd, nil
}

func execute(action string) error {
	var c config.Config
	switch action {
	case "--diagnose":
		return json.NewEncoder(os.Stdout).Encode(diagnose())
	case "--check", "--apply":
		dec := json.NewDecoder(io.LimitReader(os.Stdin, 1<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return err
		}
		if dec.Decode(new(any)) != io.EOF {
			return errors.New("只接受一份完整配置")
		}
		if action == "--check" {
			return validate(c)
		}
	case "--pause", "--restore", "--remove-owned":
	default:
		return errors.New("未知操作")
	}
	return change(action, c)
}

func main() {
	if len(os.Args) == 1 {
		if err := runForm(form); err != nil {
			if _, boxErr := windows.MessageBox(0, windows.StringToUTF16Ptr("无法打开设置，请检查 Windows PowerShell 5.1 和本机安全策略。"), windows.StringToUTF16Ptr("NexBird"), windows.MB_ICONERROR); boxErr != nil {
				os.Exit(2)
			}
			os.Exit(1)
		}
		return
	}
	if err := execute(os.Args[1]); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
