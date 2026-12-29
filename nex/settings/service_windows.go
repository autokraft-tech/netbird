package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/netbirdio/netbird/nex/config"
	"github.com/netbirdio/netbird/nex/network"
)

const clientPath = "C:\\Program Files\\NetBird\\netbird.exe"

func openService(write bool) (*mgr.Service, error) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := windows.CloseServiceHandle(manager); err != nil {
			log.Printf("close service manager: %v", err)
		}
	}()
	access := uint32(windows.SERVICE_QUERY_STATUS | windows.SERVICE_QUERY_CONFIG)
	if write {
		access |= windows.SERVICE_STOP | windows.SERVICE_START
	}
	h, err := windows.OpenService(manager, windows.StringToUTF16Ptr("NetBird"), access)
	if err != nil {
		return nil, err
	}
	return &mgr.Service{Name: "NetBird", Handle: h}, nil
}

func verifyClient(s *mgr.Service) error {
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	args, err := windows.DecomposeCommandLine(cfg.BinaryPathName)
	if err != nil || len(args) == 0 || !strings.EqualFold(args[0], clientPath) {
		return errors.New("NetBird 服务路径不匹配")
	}
	sum, err := os.ReadFile(filepath.Join(config.Dir, "client.sha256"))
	if err != nil {
		return err
	}
	f, err := os.Open(clientPath)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(string(sum)), hex.EncodeToString(h.Sum(nil))) {
		return errors.New("客户端校验失败，绑定保护可能已失效。请立即撤销管理端资源路由")
	}
	return nil
}

type service interface {
	Query() (svc.Status, error)
	Control(svc.Cmd) (svc.Status, error)
	Start(...string) error
}

func waitState(s service, expected svc.State) error {
	deadline := time.Now().Add(time.Minute)
	for time.Now().Before(deadline) {
		status, err := s.Query()
		if err != nil {
			return err
		}
		if status.State == expected {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("等待 NetBird 服务状态超时，请检查服务")
}

func offline(s service, remove bool, change func() error) error {
	status, err := s.Query()
	if err != nil {
		return err
	}
	if status.State == svc.Stopped {
		return change()
	}
	if remove || status.State != svc.Running {
		return errors.New("服务未停止或正在切换状态")
	}
	if _, err := s.Control(svc.Stop); err != nil {
		return err
	}
	if err := waitState(s, svc.Stopped); err != nil {
		return err
	}
	applyErr := change()
	if err := s.Start(); err != nil {
		return errors.Join(applyErr, fmt.Errorf("重新启动 NetBird 服务: %w", err))
	}
	return errors.Join(applyErr, waitState(s, svc.Running))
}

func update(c config.Config) error {
	if !c.Enabled {
		return config.Save(c)
	}
	undo, err := network.Apply(c)
	if err != nil {
		return err
	}
	if err := config.Save(c); err != nil {
		return errors.Join(err, undo())
	}
	return nil
}

func change(action string, c config.Config) error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("请以管理员身份运行设置程序")
	}
	if err := config.CheckDir(); err != nil {
		return err
	}
	path, err := windows.UTF16PtrFromString(filepath.Join(config.Dir, "gateway.lock"))
	if err != nil {
		return err
	}
	lock, err := windows.CreateFile(path, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return fmt.Errorf("锁定配置: %w", err)
	}
	defer func() {
		if err := windows.CloseHandle(lock); err != nil {
			log.Printf("close configuration lock: %v", err)
		}
	}()
	s, err := openService(true)
	if err != nil {
		return err
	}
	defer s.Close()
	if action == "--remove-owned" {
		return offline(s, true, network.RemoveOwned)
	}
	if err := verifyClient(s); err != nil {
		return err
	}
	switch action {
	case "--restore":
		c, err = config.Previous()
		if err != nil {
			return err
		}
	case "--pause":
		c, err = config.Load()
		if err != nil {
			// A damaged policy must not prevent a deliberate stop.
			c = config.Config{SchemaVersion: 1}
		}
		c.Enabled = false
	case "--apply":
		if !c.Enabled {
			return errors.New("暂停转发需单独确认")
		}
	default:
		return errors.New("未知操作")
	}
	if err := validate(c); err != nil {
		return err
	}
	return offline(s, false, func() error { return update(c) })
}

func validate(c config.Config) error {
	if err := config.Validate(c); err != nil {
		return err
	}
	if c.Enabled {
		return network.Validate(c)
	}
	return nil
}
