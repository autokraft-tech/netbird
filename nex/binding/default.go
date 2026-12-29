//go:build !windows || !nexbird

package binding

import (
	"context"
	"net"
	"net/netip"
)

// New leaves upstream forwarding unchanged.
func New(context.Context) *Engine { return nil }

// Dial delegates to the original host dialer.
func (e *Engine) Dial(ctx context.Context, protocol string, dst netip.AddrPort) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, protocol, dst.String())
}
