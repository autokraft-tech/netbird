package config

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestPolicyACL(t *testing.T) {
	for i, s := range []string{
		"O:BAG:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;S-1-5-32-545)",
		"O:BAG:BAD:P(A;;FA;;;S-1-5-32-545)",
		"O:S-1-5-32-545G:BAD:P(A;;FA;;;BA)",
	} {
		sd, err := windows.SecurityDescriptorFromString(s)
		require.NoError(t, err)
		if i == 0 {
			require.NoError(t, checkSecurity(sd))
		} else {
			require.Error(t, checkSecurity(sd))
		}
	}
}
