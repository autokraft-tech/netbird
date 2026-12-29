package updater

import "github.com/netbirdio/netbird/nex/version"

func isAutoUpdateSupported() bool {
	return !version.Industrial
}
