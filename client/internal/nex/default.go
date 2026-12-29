//go:build !windows || !nexbird

package nex

import (
	"context"
	"net"
	"net/netip"
)

// Industrial is false in standard builds.
const Industrial = false

// Gateway uses the host network stack without a Windows policy dependency.
type Gateway struct{}

// New leaves upstream forwarding unchanged.
func New(context.Context) *Gateway { return nil }

// Dial delegates to the original host dialer.
func (*Gateway) Dial(ctx context.Context, protocol string, dst netip.AddrPort) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, protocol, dst.String())
}
