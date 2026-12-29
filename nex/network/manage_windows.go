package network

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"time"

	"github.com/netbirdio/netbird/nex/config"
)

type manager struct {
	exits     func() ([]Exit, error)
	list      func() ([]Adapter, error)
	route     func(netip.Addr) (uint32, error)
	primary   func(netip.Addr, uint32) (netip.Addr, error)
	add       func(Adapter, Address) error
	remove    func(Adapter, Address) error
	persisted func(Adapter, Address) error
	dir       string
}

func system() manager {
	return manager{InternetRoutes, List, route, primary, addIP, removeIP, verifyPersistent, config.Dir}
}

type plan struct {
	exits     []Exit
	iface     Adapter
	secondary Address
	dst       netip.Addr
	original  netip.Addr
	create    bool
}

func destination(s string) (netip.Addr, error) {
	if ip, err := netip.ParseAddr(s); err == nil && ip.Is4() {
		return ip.Unmap(), nil
	}
	p, err := netip.ParsePrefix(s)
	if err != nil || !p.Addr().Is4() {
		return netip.Addr{}, errors.New("invalid destination")
	}
	ip := p.Masked().Addr().Unmap()
	if p.Bits() < 31 {
		ip = ip.Next()
	}
	return ip, nil
}

func adapterByID(all []Adapter, id string) (Adapter, error) {
	for _, a := range all {
		if normalized(a.ID) == normalized(id) {
			return a, nil
		}
	}
	return Adapter{}, errors.New("selected interface not found")
}

func findAddress(a Adapter, ip netip.Addr) (Address, bool) {
	for _, entry := range a.Addresses {
		if entry.IP == ip {
			return entry, true
		}
	}
	return Address{}, false
}

func (m manager) inspect(r config.Rule) (plan, error) {
	all, err := m.list()
	if err != nil {
		return plan{}, err
	}
	a, err := adapterByID(all, r.InterfaceID)
	if err != nil {
		return plan{}, err
	}
	if !a.Up || a.Index == 0 {
		return plan{}, errors.New("interface is down")
	}
	exits, err := m.exits()
	if err != nil {
		return plan{}, fmt.Errorf("读取 IPv4 出口路由: %w", err)
	}
	if len(exits) == 0 {
		return plan{}, errors.New("未找到 IPv4 默认出口，请先检查 WAN 网卡")
	}
	for _, exit := range exits {
		if exit.Index == a.Index {
			return plan{}, fmt.Errorf("PLC 网卡存在 %s 出口路由，请先核实默认网关", exit.Prefix)
		}
	}
	dst, err := destination(r.Destination)
	if err != nil {
		return plan{}, err
	}
	index, err := m.route(dst)
	if err != nil {
		return plan{}, err
	}
	if index != a.Index {
		return plan{}, errors.New("destination uses another interface")
	}
	src, err := netip.ParseAddr(r.SourceIP)
	if err != nil || !src.Is4() || !src.IsGlobalUnicast() {
		return plan{}, errors.New("invalid secondary IPv4")
	}
	src = src.Unmap()
	for _, other := range all {
		if other.Index != index {
			if _, ok := findAddress(other, src); ok {
				return plan{}, errors.New("address is assigned to another interface")
			}
		}
	}
	ip, err := m.primary(dst, index)
	if err != nil {
		return plan{}, err
	}
	main, ok := findAddress(a, ip)
	if !ok || main.IP == src || main.SkipAsSource || main.State != "Preferred" {
		return plan{}, errors.New("no independent preferred primary address")
	}
	p := plan{exits: exits, iface: a, dst: dst, original: ip}
	if existing, ok := findAddress(a, src); ok {
		p.secondary = existing
		return p, ready(existing, r.PrefixLength)
	}
	if !r.ManageAddress {
		return plan{}, errors.New("secondary address is missing")
	}
	if a.DHCP || !main.Manual {
		return plan{}, errors.New("DHCP or non-static primary, refusing address creation")
	}
	if !a.dadEnabled {
		return plan{}, errors.New("duplicate address detection is disabled or unavailable")
	}
	network := netip.PrefixFrom(main.IP, main.PrefixLength)
	if !network.Contains(src) || main.PrefixLength != r.PrefixLength {
		return plan{}, errors.New("secondary IP must share the primary subnet and prefix length")
	}
	p.create = true
	p.secondary = Address{IP: src, PrefixLength: r.PrefixLength, SkipAsSource: true}
	return p, nil
}

// Validate checks each enabled rule without modifying the system.
func Validate(c config.Config) error { return system().validate(c) }

func (m manager) validate(c config.Config) error {
	if err := config.Validate(c); err != nil {
		return err
	}
	if !c.Enabled {
		return nil
	}
	for _, r := range c.Rules {
		if !r.Enabled {
			continue
		}
		if _, err := m.inspect(r); err != nil {
			return fmt.Errorf("%s: %w", r.Name, err)
		}
	}
	return nil
}

// Apply requires exclusive administrator access while the gateway is stopped.
// Call rollback if publishing the configuration fails.
func Apply(c config.Config) (rollback func() error, err error) {
	if err := config.CheckDir(); err != nil {
		return nil, err
	}
	return system().apply(c)
}

func (m manager) apply(c config.Config) (func() error, error) {
	if err := m.validate(c); err != nil {
		return nil, err
	}
	var created []owner
	rollback := func() error {
		var errs []error
		for _, o := range slices.Backward(created) {
			errs = append(errs, m.release(o))
		}
		return errors.Join(errs...)
	}
	if !c.Enabled {
		return rollback, nil
	}
	for _, r := range c.Rules {
		if !r.Enabled {
			continue
		}
		p, err := m.inspect(r)
		if err != nil {
			return nil, errors.Join(err, rollback())
		}
		if !p.create {
			continue
		}
		if err := m.add(p.iface, p.secondary); err != nil {
			return nil, errors.Join(err, rollback())
		}
		o, err := m.identify(p)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("address created but ownership uncertain; inspect manually: %w", err), rollback())
		}
		created = append(created, o)
		if err := m.record(o); err != nil {
			return nil, errors.Join(err, rollback())
		}
		if err := m.confirm(p, o); err != nil {
			return nil, errors.Join(err, rollback())
		}
	}
	return rollback, nil
}

func (m manager) identify(p plan) (owner, error) {
	adapters, err := m.list()
	if err != nil {
		return owner{}, err
	}
	a, err := adapterByID(adapters, p.iface.ID)
	if err != nil {
		return owner{}, err
	}
	current, ok := findAddress(a, p.secondary.IP)
	if !ok || current.Created <= 0 || current.PrefixLength != p.secondary.PrefixLength || !current.SkipAsSource {
		return owner{}, errors.New("address fingerprint unavailable")
	}
	return owner{ID: a.ID, Address: current}, nil
}

func (m manager) confirm(p plan, o owner) error {
	deadline := time.Now().Add(15 * time.Second)
	for {
		current, err := m.identify(p)
		if err != nil {
			return err
		}
		if current.Created != o.Created {
			return errors.New("address replaced during validation")
		}
		if current.State != "Tentative" || time.Now().After(deadline) {
			if err := ready(current.Address, p.secondary.PrefixLength); err != nil {
				return err
			}
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err := m.persisted(p.iface, o.Address); err != nil {
		return err
	}
	index, err := m.route(p.dst)
	if err != nil {
		return err
	}
	if index != p.iface.Index {
		return errors.New("outbound interface changed")
	}
	src, err := m.primary(p.dst, index)
	if err != nil {
		return err
	}
	after, err := m.exits()
	if err != nil {
		return err
	}
	if !slices.Equal(p.exits, after) {
		return errors.New("添加辅助 IP 后 IPv4 出口发生变化，已中止配置")
	}
	if src != p.original {
		return errors.New("automatic primary address changed")
	}
	return nil
}
