package updater

import "github.com/netbirdio/netbird/client/internal/nex"

func isAutoUpdateSupported() bool {
	return !nex.Industrial
}
