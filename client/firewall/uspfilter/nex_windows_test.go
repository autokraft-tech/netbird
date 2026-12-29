//go:build nexbird

package uspfilter

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNexBirdRejectsNativeBypass(t *testing.T) {
	t.Setenv(EnvDisableUserspaceRouting, "false")
	m := Manager{disableServerRoutes: true}
	require.NoError(t, m.determineRouting())
	require.False(t, m.nativeRouter.Load(), "native path must never bypass binding")
	require.False(t, m.routingEnabled.Load(), "disable resource forwarding")
}
