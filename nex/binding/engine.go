// Package binding confines source selection to authorized resource sockets.
package binding

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"syscall"

	"github.com/netbirdio/netbird/nex/config"
)

type checkFunc func(config.Rule, netip.Addr) (uint32, error)
type controlFunc func(uint32, syscall.RawConn) error

type flow struct {
	rule     config.Rule
	dst      netip.AddrPort
	protocol string
	actual   netip.Addr
	index    uint32
}

// Engine holds one policy generation for the forwarder's lifetime.
type Engine struct {
	policy  config.Config
	check   checkFunc
	pin     controlFunc
	report  func(flow, error)
	mu      sync.Mutex
	active  map[*socket]flow
	blocked error
}

func blocked(reason string) error { return fmt.Errorf("industrial forwarding suspended: %s", reason) }

func (e *Engine) dial(ctx context.Context, protocol string, dst netip.AddrPort) (net.Conn, error) {
	if e == nil || !e.policy.Enabled {
		return nil, blocked("inactive")
	}
	e.mu.Lock()
	err := e.blocked
	e.mu.Unlock()
	if err != nil {
		return nil, err
	}
	r, matched := e.policy.Match(dst.Addr(), protocol)
	if !matched {
		return (&net.Dialer{}).DialContext(ctx, protocol, dst.String())
	}

	f := flow{rule: r, dst: dst, protocol: protocol}
	conn, err := e.connect(ctx, &f)
	if e.report != nil {
		e.report(f, err)
	}
	return conn, err
}

func (e *Engine) connect(ctx context.Context, f *flow) (net.Conn, error) {
	src, err := netip.ParseAddr(f.rule.SourceIP)
	if err != nil || !src.Is4() {
		return nil, blocked("invalid source")
	}
	idx, err := e.check(f.rule, f.dst.Addr())
	if err != nil {
		return nil, err
	}
	if idx == 0 {
		return nil, blocked("missing interface")
	}
	f.index = idx
	d := net.Dialer{Control: func(_, _ string, c syscall.RawConn) error { return e.pin(idx, c) }}
	switch f.protocol {
	case "tcp":
		d.LocalAddr = &net.TCPAddr{IP: src.AsSlice()}
	case "udp":
		d.LocalAddr = &net.UDPAddr{IP: src.AsSlice()}
	default:
		return nil, blocked("unknown protocol")
	}
	conn, err := d.DialContext(ctx, f.protocol+"4", f.dst.String())
	if err != nil {
		return nil, err
	}
	local, err := netip.ParseAddrPort(conn.LocalAddr().String())
	f.actual = local.Addr().Unmap()
	if err != nil || f.actual != src || local.Port() == 0 {
		return nil, errors.Join(blocked("unexpected local endpoint"), conn.Close())
	}

	s := &socket{Conn: conn, owner: e}
	e.mu.Lock()
	err = e.blocked
	if err == nil {
		e.active[s] = *f
	}
	e.mu.Unlock()
	if err == nil {
		err = e.verify(*f)
	}
	if err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

func (e *Engine) verify(f flow) error {
	idx, err := e.check(f.rule, f.dst.Addr())
	if err != nil {
		return err
	}
	if idx != f.index {
		return blocked("interface changed")
	}
	return nil
}

func (e *Engine) recheck(stop error) {
	e.mu.Lock()
	if stop != nil {
		e.blocked = stop
	}
	snapshot := make(map[*socket]flow, len(e.active))
	for s, f := range e.active {
		snapshot[s] = f
	}
	e.mu.Unlock()
	for s, f := range snapshot {
		err := stop
		if err == nil {
			err = e.verify(f)
		}
		if err != nil {
			err = errors.Join(err, s.Close())
			if e.report != nil {
				e.report(f, err)
			}
		}
	}
}

type socket struct {
	net.Conn
	owner *Engine
	once  sync.Once
	err   error
}

// Close unregisters the socket before closing the OS handle.
func (s *socket) Close() error {
	s.once.Do(func() {
		s.owner.mu.Lock()
		delete(s.owner.active, s)
		s.owner.mu.Unlock()
		s.err = s.Conn.Close()
	})
	return s.err
}

// CloseWrite preserves netrelay's TCP half-close contract.
func (s *socket) CloseWrite() error {
	if c, ok := s.Conn.(*net.TCPConn); ok {
		return c.CloseWrite()
	}
	return net.ErrClosed
}
