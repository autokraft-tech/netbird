//go:build nexbird

package binding

import (
	"context"
	"errors"
	"math/bits"
	"net"
	"net/netip"
	"reflect"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"github.com/netbirdio/netbird/nex/config"
	"github.com/netbirdio/netbird/nex/network"
)

// New loads policy synchronously before transport handlers are registered.
func New(ctx context.Context) *Engine {
	e := &Engine{check: network.Check, pin: pin, active: make(map[*socket]flow)}
	c, err := config.Load()
	if err != nil {
		log.Warn("NexBird: policy unavailable, IPv4 resource forwarding suspended")
		record("ConfigurationError", flow{}, err)
		return e
	}
	if !c.Enabled {
		record("Disabled", flow{}, nil)
		return e
	}
	e.policy = c
	e.report = func(f flow, err error) {
		state := "Healthy"
		if err != nil {
			state = "Degraded"
		}
		record(state, f, err)
	}
	record("Initializing", flow{}, nil)
	go e.watch(ctx)
	return e
}

// Dial keeps host-local and IPv6 destinations outside the IPv4 resource policy.
func (e *Engine) Dial(ctx context.Context, protocol string, dst netip.AddrPort) (net.Conn, error) {
	ip := dst.Addr().Unmap()
	if !ip.Is4() || ip.IsLoopback() {
		return (&net.Dialer{}).DialContext(ctx, protocol, dst.String())
	}
	rows, err := winipcfg.GetUnicastIPAddressTable(windows.AF_INET)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].Address.Addr().Unmap() == ip {
			return (&net.Dialer{}).DialContext(ctx, protocol, dst.String())
		}
	}
	return e.dial(ctx, protocol, netip.AddrPortFrom(ip, dst.Port()))
}

func pin(index uint32, c syscall.RawConn) error {
	// IP_UNICAST_IF takes an IPv4 interface index in network byte order.
	const ipUnicastIF = 31
	var sockErr error
	err := c.Control(func(fd uintptr) {
		sockErr = windows.SetsockoptInt(windows.Handle(fd), windows.IPPROTO_IP, ipUnicastIF, int(bits.ReverseBytes32(index)))
	})
	return errors.Join(err, sockErr)
}

type subscription interface{ Unregister() error }

func unsubscribe(s subscription) {
	if err := s.Unregister(); err != nil {
		log.Debugf("NexBird: unregister notification: %v", err)
	}
}

func (e *Engine) watch(ctx context.Context) {
	changed := make(chan struct{}, 1)
	notify := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	if h, err := winipcfg.RegisterUnicastAddressChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibUnicastIPAddressRow) { notify() }); err == nil {
		defer unsubscribe(h)
	} else {
		log.Warn("NexBird: address notifications unavailable")
	}
	if h, err := winipcfg.RegisterRouteChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibIPforwardRow2) { notify() }); err == nil {
		defer unsubscribe(h)
	} else {
		log.Warn("NexBird: route notifications unavailable")
	}
	if h, err := winipcfg.RegisterInterfaceChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibIPInterfaceRow) { notify() }); err == nil {
		defer unsubscribe(h)
	} else {
		log.Warn("NexBird: interface notifications unavailable")
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	notify()
	for {
		select {
		case <-ctx.Done():
			e.recheck(ctx.Err())
			return
		case <-ticker.C:
		case <-changed:
		}
		c, err := config.Load()
		if err != nil || !reflect.DeepEqual(c, e.policy) {
			err = errors.Join(err, blocked("policy changed, restart required"))
			e.recheck(err)
			record("ConfigurationError", flow{}, err)
			return
		}
		e.recheck(nil)
		e.health()
	}
}

func (e *Engine) health() {
	var last error
	var failed, ready int
	for _, r := range e.policy.Rules {
		if !r.Enabled {
			continue
		}
		dst, err := netip.ParseAddr(r.Destination)
		if err != nil {
			p := netip.MustParsePrefix(r.Destination)
			dst = p.Addr()
			if p.Bits() < 31 {
				dst = dst.Next()
			}
		}
		if _, err := e.check(r, dst); err != nil {
			last = err
			failed++
		} else {
			ready++
		}
	}
	state := "Healthy"
	if failed > 0 {
		state = "Degraded"
	}
	if ready == 0 {
		state = "Blocked"
	}
	record(state, flow{}, last)
}
