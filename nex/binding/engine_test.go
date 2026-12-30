package binding

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/netbirdio/netbird/nex/config"
	"github.com/stretchr/testify/require"
)

func loopEngine() *Engine {
	return &Engine{
		policy: config.Config{Enabled: true, Rules: []config.Rule{{Enabled: true, Destination: "127.0.0.1", SourceIP: "127.0.0.2", Protocols: []string{"tcp", "udp"}}}},
		check:  func(config.Rule, netip.Addr) (uint32, error) { return 1, nil },
		pin:    func(uint32, syscall.RawConn) error { return nil },
		active: make(map[*socket]flow)}
}

func TestTCPSource(t *testing.T) {
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer ln.Close()
	require.NoError(t, ln.SetDeadline(time.Now().Add(3*time.Second)))
	dst := ln.Addr().(*net.TCPAddr).AddrPort()
	e := loopEngine()
	for _, matched := range []bool{true, false} {
		if !matched {
			e.policy.Rules = nil
		}
		conn, err := e.dial(t.Context(), "tcp", dst)
		require.NoError(t, err)
		peer, err := ln.AcceptTCP()
		require.NoError(t, err)
		peerAddr := peer.RemoteAddr().(*net.TCPAddr).AddrPort()
		require.NotZero(t, peerAddr.Port(), "OS assigned port")
		require.Equal(t, matched, peerAddr.Addr().Unmap() == netip.MustParseAddr("127.0.0.2"), "server observes selected source")
		require.NoError(t, conn.Close())
		require.NoError(t, peer.Close())
	}
}

func TestUDPSourceAndRevocation(t *testing.T) {
	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer server.Close()
	require.NoError(t, server.SetDeadline(time.Now().Add(3*time.Second)))
	e := loopEngine()
	dst := server.LocalAddr().(*net.UDPAddr).AddrPort()
	c, err := e.dial(t.Context(), "udp", dst)
	require.NoError(t, err)
	for range 2 {
		_, err = c.Write([]byte("ads"))
		require.NoError(t, err)
		var b [16]byte
		n, from, err := server.ReadFromUDPAddrPort(b[:])
		require.NoError(t, err)
		require.Equal(t, "ads", string(b[:n]), "payload preserved")
		require.Equal(t, "127.0.0.2", from.Addr().Unmap().String(), "UDP source")
		require.Equal(t, c.LocalAddr().(*net.UDPAddr).AddrPort().Port(), from.Port(), "session retains port")
	}
	old := e.check
	e.check = func(config.Rule, netip.Addr) (uint32, error) { return 0, errors.New("address missing") }
	e.recheck(nil)
	_, err = c.Write([]byte("late"))
	require.Error(t, err)
	require.Empty(t, e.active, "revoked session removed")
	e.check = old
	next, err := e.dial(t.Context(), "udp", dst)
	require.NoError(t, err)
	e.recheck(errors.New("changed"))
	_, err = next.Write([]byte("late"))
	require.Error(t, err)
	_, err = e.dial(t.Context(), "udp", dst)
	require.Error(t, err)
}

func TestNoFallback(t *testing.T) {
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer ln.Close()
	dst := ln.Addr().(*net.TCPAddr).AddrPort()
	for _, proto := range []string{"tcp", "udp"} {
		e := loopEngine()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err = e.dial(ctx, proto, dst)
		require.ErrorIs(t, err, context.Canceled)
		ctx, cancel = context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
		_, err = e.dial(ctx, proto, dst)
		cancel()
		require.ErrorIs(t, err, context.DeadlineExceeded)
		e.pin = func(uint32, syscall.RawConn) error { return errors.New("pin denied") }
		_, err = e.dial(t.Context(), proto, dst)
		require.ErrorContains(t, err, "pin denied")
		e = loopEngine()
		e.policy.Rules[0].SourceIP = "192.0.2.250"
		_, err = e.dial(t.Context(), proto, dst)
		require.Error(t, err)
		e.policy.Enabled = false
		_, err = e.dial(t.Context(), proto, dst)
		require.Error(t, err)
	}
	require.NoError(t, ln.SetDeadline(time.Now().Add(100*time.Millisecond)))
	_, err = ln.Accept()
	require.ErrorIs(t, err, os.ErrDeadlineExceeded)
}

func TestConcurrentShutdown(t *testing.T) {
	e := loopEngine()
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if c, err := e.dial(t.Context(), "udp", netip.MustParseAddrPort("127.0.0.1:9")); err == nil {
				_ = c.Close()
			}
		})
	}
	e.recheck(errors.New("stopped"))
	wg.Wait()
	require.Empty(t, e.active, "no sockets retained after stop")
}
