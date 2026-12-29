//go:build nexbird

package forwarder

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/udp"
	"gvisor.dev/gvisor/pkg/waiter"

	nblog "github.com/netbirdio/netbird/client/firewall/uspfilter/log"
	"github.com/netbirdio/netbird/client/internal/nex"
)

func TestNexBirdUDPReuseAndEviction(t *testing.T) {
	s := stack.New(stack.Options{NetworkProtocols: []stack.NetworkProtocolFactory{ipv4.NewProtocol}, TransportProtocols: []stack.TransportProtocolFactory{udp.NewProtocol}})
	defer s.Close()
	var wq waiter.Queue
	ep, epErr := s.NewEndpoint(udp.ProtocolNumber, ipv4.ProtocolNumber, &wq)
	require.Nil(t, epErr, "create real netstack socket")
	logger := nblog.NewFromLogrus(logrus.StandardLogger())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		require.NoError(t, logger.Stop(ctx))
	})
	flows := &recordingFlowLogger{}
	f := &Forwarder{ctx: t.Context(), gateway: &nex.Gateway{}, logger: logger, flowLogger: flows, udpForwarder: newUDPForwarder(1500, logger, flows)}
	defer f.udpForwarder.Stop()
	id := stack.TransportEndpointID{RemoteAddress: addrFromNetipAddr(netip.MustParseAddr("100.64.0.1")), RemotePort: 40001, LocalAddress: addrFromNetipAddr(netip.MustParseAddr("192.168.1.1")), LocalPort: 48899}
	out, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(f.ctx)
	defer cancel()
	p := &udpPacketConn{conn: gonet.NewUDPConn(&wq, ep), outConn: out, cancel: cancel, ep: ep}
	p.updateLastSeen()
	f.udpForwarder.Lock()
	f.udpForwarder.conns[id] = p
	f.udpForwarder.Unlock()
	require.True(t, f.handleUDP(udp.NewForwarderRequest(nil, id, nil)), "same tuple reuses cached socket")
	done := make(chan struct{})
	go func() { f.proxyUDP(ctx, p, id, ep); close(done) }()
	require.NoError(t, out.Close())
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("revocation left UDP copy running")
	}
	f.udpForwarder.RLock()
	_, ok := f.udpForwarder.conns[id]
	f.udpForwarder.RUnlock()
	require.False(t, ok, "revoked session was evicted")
	require.Len(t, flows.events, 1, "one end event")
}
