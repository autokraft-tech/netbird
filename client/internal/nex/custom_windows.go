//go:build nexbird

package nex

import (
	"context"
	"errors"
	"net"
	"net/netip"

	"github.com/netbirdio/netbird/nex/binding"
)

// Industrial identifies builds with mandatory Windows forwarding protection.
const Industrial = true

// Gateway binds the forwarder's sockets to the protected Windows interface.
type Gateway struct {
	engine *binding.Engine
}

// New reads the policy before the forwarder starts accepting traffic.
func New(ctx context.Context) *Gateway {
	return &Gateway{engine: binding.New(ctx)}
}

// Dial refuses forwarding until a policy engine has been initialized.
func (g *Gateway) Dial(ctx context.Context, protocol string, dst netip.AddrPort) (net.Conn, error) {
	if g == nil || g.engine == nil {
		return nil, errors.New("gateway is not initialized")
	}
	return g.engine.Dial(ctx, protocol, dst)
}
