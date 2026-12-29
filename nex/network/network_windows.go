// Package network manages secondary IPv4 addresses on Windows gateways.
package network

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"github.com/netbirdio/netbird/nex/config"
)

// Adapter identifies a network interface by GUID across renames and reboots.
type Adapter struct {
	ID         string
	Name       string
	Index      uint32
	MAC        string
	DHCP       bool
	Up         bool
	Physical   bool
	Addresses  []Address
	dadEnabled bool
}

// Address describes one Windows IPv4 unicast row.
type Address struct {
	IP           netip.Addr
	PrefixLength int
	SkipAsSource bool
	State        string
	Created      int64
	Manual       bool
}

func address(row winipcfg.MibUnicastIPAddressRow) Address {
	states := [...]string{"Invalid", "Tentative", "Duplicate", "Deprecated", "Preferred"}
	state := "Unknown"
	if row.DadState < winipcfg.DadState(len(states)) {
		state = states[row.DadState]
	}
	return Address{
		IP:           row.Address.Addr().Unmap(),
		PrefixLength: int(row.OnLinkPrefixLength),
		SkipAsSource: row.SkipAsSource,
		State:        state,
		Created:      row.CreationTimeStamp,
		Manual:       row.PrefixOrigin == winipcfg.PrefixOriginManual,
	}
}

// List includes virtual adapters so isolated VM gateways can also be configured.
func List() ([]Adapter, error) {
	adapters, err := winipcfg.GetAdaptersAddresses(windows.AF_INET, winipcfg.GAAFlagDefault)
	if err != nil {
		return nil, fmt.Errorf("enumerate adapters: %w", err)
	}
	rows, err := winipcfg.GetUnicastIPAddressTable(windows.AF_INET)
	if err != nil {
		return nil, fmt.Errorf("enumerate IPv4 addresses: %w", err)
	}
	result := make([]Adapter, 0, len(adapters))
	for _, a := range adapters {
		if a.IfIndex == 0 || a.IfType == winipcfg.IfTypeSoftwareLoopback {
			continue
		}
		guid, err := a.LUID.GUID()
		if err != nil {
			return nil, fmt.Errorf("adapter GUID: %w", err)
		}
		adapter := Adapter{ID: guid.String(), Name: a.FriendlyName(), Index: a.IfIndex, MAC: net.HardwareAddr(a.PhysicalAddress()).String(), DHCP: a.Flags&winipcfg.IPAAFlagDhcpv4Enabled != 0, Up: a.OperStatus == winipcfg.IfOperStatusUp}
		if row, err := a.LUID.Interface(); err == nil {
			adapter.Physical = row.InterfaceAndOperStatusFlags&winipcfg.IAOSFHardwareInterface != 0
		}
		if row, err := a.LUID.IPInterface(windows.AF_INET); err == nil {
			adapter.dadEnabled = row.DadTransmits > 0
		}
		for _, row := range rows {
			if row.InterfaceLUID == a.LUID {
				adapter.Addresses = append(adapter.Addresses, address(row))
			}
		}
		result = append(result, adapter)
	}
	return result, nil
}

func normalized(id string) string {
	return "{" + strings.ToUpper(strings.Trim(id, "{}")) + "}"
}

func route(dst netip.Addr) (uint32, error) {
	if !dst.Is4() {
		return 0, errors.New("expected IPv4 destination")
	}
	var index uint32
	if err := windows.GetBestInterfaceEx(&windows.SockaddrInet4{Addr: dst.As4()}, &index); err != nil {
		return 0, fmt.Errorf("resolve route: %w", err)
	}
	return index, nil
}

func ready(a Address, prefix int) error {
	if !a.SkipAsSource || a.PrefixLength != prefix || a.State != "Preferred" {
		return fmt.Errorf("secondary address /%d, state %s, SkipAsSource=%t", a.PrefixLength, a.State, a.SkipAsSource)
	}
	return nil
}

// Check resolves the current interface index and verifies unicast and route state.
func Check(r config.Rule, dst netip.Addr) (uint32, error) {
	guid, err := windows.GUIDFromString(normalized(r.InterfaceID))
	if err != nil {
		return 0, fmt.Errorf("parse adapter GUID: %w", err)
	}
	luid, err := winipcfg.LUIDFromGUID(&guid)
	if err != nil {
		return 0, fmt.Errorf("resolve adapter: %w", err)
	}
	source, err := netip.ParseAddr(r.SourceIP)
	if err != nil || !source.Is4() {
		return 0, errors.New("expected IPv4 source")
	}
	row, err := luid.IPAddress(source.Unmap())
	if err != nil {
		return 0, fmt.Errorf("query secondary IP: %w", err)
	}
	if err := ready(address(*row), r.PrefixLength); err != nil {
		return 0, err
	}
	iface, err := luid.Interface()
	if err != nil {
		return 0, fmt.Errorf("query adapter: %w", err)
	}
	index, err := route(dst)
	if err != nil {
		return 0, err
	}
	if index == 0 || index != iface.InterfaceIndex || iface.OperStatus != winipcfg.IfOperStatusUp {
		return 0, errors.New("route does not use selected active adapter")
	}
	return index, nil
}

var bestRoute = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetBestRoute2")

// Compare automatic source selection before and after adding the secondary IP.
func primary(dst netip.Addr, index uint32) (netip.Addr, error) {
	var target, src winipcfg.RawSockaddrInet
	if err := target.SetAddr(dst); err != nil {
		return netip.Addr{}, err
	}
	var row winipcfg.MibIPforwardRow2
	code, _, _ := bestRoute.Call(0, uintptr(index), 0, uintptr(unsafe.Pointer(&target)), 0, uintptr(unsafe.Pointer(&row)), uintptr(unsafe.Pointer(&src)))
	if code != 0 {
		return netip.Addr{}, fmt.Errorf("automatic source selection: %w", syscall.Errno(code))
	}
	return src.Addr().Unmap(), nil
}
