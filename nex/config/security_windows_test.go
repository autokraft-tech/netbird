package config

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestPolicyACL(t *testing.T) {
	for i, s := range []string{"O:BAG:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)", "O:BAG:BAD:P(A;;FA;;;BU)", "O:BUG:BAD:P(A;;FA;;;BA)"} {
		sd, err := windows.SecurityDescriptorFromString(s)
		require.NoError(t, err)
		if i == 0 {
			require.NoError(t, checkSecurity(sd))
		} else {
			require.Error(t, checkSecurity(sd))
		}
	}
}
