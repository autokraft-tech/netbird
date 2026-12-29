//go:build nexbird

package updater

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNexBirdRejectsOfficialInstaller(t *testing.T) {
	m := Manager{autoUpdateSupported: isAutoUpdateSupported}
	require.ErrorContains(t, m.Install(t.Context()), "not supported")
}
