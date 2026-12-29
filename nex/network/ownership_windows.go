package network

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"

	"github.com/netbirdio/netbird/nex/config"
)

type owner struct {
	ID string
	Address
}

func (m manager) path(o owner) string {
	return filepath.Join(m.dir, fmt.Sprintf("owned-%s-%d.json", o.IP, o.Created))
}

func (m manager) record(o owner) error {
	f, err := os.OpenFile(m.path(o), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create ownership record: %w", err)
	}
	return errors.Join(json.NewEncoder(f).Encode(o), f.Sync(), f.Close())
}

func (m manager) release(o owner) error {
	adapters, err := m.list()
	if err != nil {
		return err
	}
	a, err := adapterByID(adapters, o.ID)
	if err != nil {
		return err
	}
	row, found := findAddress(a, o.IP)
	if !found || !o.IP.Is4() || !o.SkipAsSource || !row.SkipAsSource || row.PrefixLength != o.PrefixLength || o.Created <= 0 || row.Created != o.Created {
		return errors.New("cannot confirm original secondary address, retained for manual review")
	}
	if err := m.remove(a, row); err != nil {
		return err
	}
	if err := os.Remove(m.path(o)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// RemoveOwned removes only original rows whose creation timestamps still match.
func RemoveOwned() error {
	if err := config.CheckDir(); err != nil {
		return err
	}
	return system().cleanup()
}

func (m manager) cleanup() error {
	paths, err := filepath.Glob(filepath.Join(m.dir, "owned-*.json"))
	if err != nil {
		return err
	}
	var errs []error
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var o owner
		if err := json.Unmarshal(data, &o); err != nil || m.path(o) != path {
			errs = append(errs, fmt.Errorf("invalid ownership record %s", filepath.Base(path)))
			continue
		}
		errs = append(errs, m.release(o))
	}
	return errors.Join(errs...)
}

// Only fixed operations are allowed. Adapter data never becomes PowerShell code.
const preflight = `
$ErrorActionPreference = 'Stop'
$env:PSModulePath = "$PSHOME\Modules"
Import-Module "$PSHOME\Modules\NetTCPIP\NetTCPIP.psd1"
Import-Module "$PSHOME\Modules\NetAdapter\NetAdapter.psd1"
$idx = [uint32]$env:NEX_INDEX
$ip = [ipaddress]$env:NEX_IP
$prefix = [byte]$env:NEX_PREFIX
$nic = @(Get-NetAdapter -IncludeHidden | Where-Object { $_.ifIndex -eq $idx })
if ($nic.Count -ne 1 -or [guid]$nic[0].InterfaceGuid -ne [guid]$env:NEX_GUID) { throw 'Adapter identity changed' }
function Get-Rows($store) {
 @(Get-NetIPAddress -AddressFamily IPv4 -PolicyStore $store | Where-Object { $_.IPAddress -eq $ip.IPAddressToString })
}
function Confirm-Row($row) {
 if ($row.InterfaceIndex -ne $idx -or !$row.SkipAsSource -or $row.PrefixLength -ne $prefix -or $row.PrefixOrigin -ne 'Manual') { throw 'Secondary address changed' }
}
$stored = @(Get-Rows PersistentStore)
`

func addIP(a Adapter, addr Address) error {
	return run(a, addr, `
if ($stored.Count -ne 0 -or @(Get-Rows ActiveStore).Count -ne 0) { throw 'Address already exists' }
$iface = Get-NetIPInterface -InterfaceIndex $idx -AddressFamily IPv4
if ($iface.Dhcp -ne 'Disabled' -or $iface.DadTransmits -lt 1) { throw 'Static IPv4 and DAD required' }
New-NetIPAddress -InterfaceIndex $idx -IPAddress $ip.IPAddressToString -PrefixLength $prefix -SkipAsSource $true -AddressFamily IPv4 -Confirm:$false | Out-Null
`)
}

func verifyPersistent(a Adapter, addr Address) error {
	return run(a, addr, `
if ($stored.Count -ne 1) { throw 'Persistent address missing' }
Confirm-Row $stored[0]
`)
}

func removeIP(a Adapter, addr Address) error {
	return run(a, addr, `
$active = @(Get-Rows ActiveStore)
if ($active.Count -ne 1 -or $stored.Count -gt 1) { throw 'Cannot confirm ownership' }
Confirm-Row $active[0]
if ($stored.Count -eq 1) { Confirm-Row $stored[0] }
Remove-NetIPAddress -InterfaceIndex $idx -IPAddress $ip.IPAddressToString -AddressFamily IPv4 -Confirm:$false
if (@(Get-Rows ActiveStore).Count -or @(Get-Rows PersistentStore).Count) { throw 'Incomplete removal' }
`)
}

func run(a Adapter, addr Address, operation string) error {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", preflight+operation)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NEX_GUID="+a.ID, "NEX_INDEX="+strconv.FormatUint(uint64(a.Index), 10), "NEX_IP="+addr.IP.String(), "NEX_PREFIX="+strconv.Itoa(addr.PrefixLength))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("NetTCPIP operation (check active and persistent addresses): %w", err)
	}
	return nil
}
