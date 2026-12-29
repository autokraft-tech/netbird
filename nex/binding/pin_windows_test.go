//go:build nexbird

package binding

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"

	"github.com/netbirdio/netbird/nex/config"
)

// TestWindowsPin checks Winsock byte order using only the loopback adapter.
func TestWindowsPin(t *testing.T) {
	var index uint32
	require.NoError(t, windows.GetBestInterfaceEx(&windows.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}, &index))
	e := loopEngine()
	e.check = func(config.Rule, netip.Addr) (uint32, error) { return index, nil }
	e.pin = pin
	server, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer server.Close()
	c, err := e.dial(t.Context(), "udp", server.LocalAddr().(*net.UDPAddr).AddrPort())
	require.NoError(t, err)
	defer c.Close()
	require.NoError(t, server.SetReadDeadline(time.Now().Add(2*time.Second)))
	_, err = c.Write([]byte{7})
	require.NoError(t, err)
	var b [8]byte
	_, from, err := server.ReadFromUDPAddrPort(b[:])
	require.NoError(t, err)
	require.Equal(t, "127.0.0.2", from.Addr().Unmap().String(), "Winsock retained pinned source")
}
