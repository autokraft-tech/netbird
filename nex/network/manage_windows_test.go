package network

import (
	"errors"
	"net/netip"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/netbirdio/netbird/nex/config"
)

func fixture(t *testing.T) (manager, config.Config, *Adapter) {
	t.Helper()
	a := &Adapter{ID: "{A1234567-0000-0000-0000-000000000000}", Name: "Ethernet 2", Up: true, Index: 4, dadEnabled: true, Addresses: []Address{{Manual: true, IP: netip.MustParseAddr("192.168.1.2"), State: "Preferred", PrefixLength: 24}}}
	r := config.Rule{Name: "PLC", InterfaceID: "a1234567-0000-0000-0000-000000000000", Enabled: true, ManageAddress: true, Destination: "192.168.1.0/24", SourceIP: "192.168.1.250", PrefixLength: 24, Protocols: []string{"tcp", "udp"}, Strict: true}
	m := manager{
		exits: func() ([]Exit, error) { return []Exit{{Index: 7}}, nil },
		list:  func() ([]Adapter, error) { return []Adapter{*a}, nil },
		route: func(dst netip.Addr) (uint32, error) {
			require.Equal(t, "192.168.1.1", dst.String(), "representative destination")
			return 4, nil
		},
		primary: func(netip.Addr, uint32) (netip.Addr, error) { return a.Addresses[0].IP, nil },
		add: func(_ Adapter, row Address) error {
			row.State = "Preferred"
			row.Created = 101
			a.Addresses = append(a.Addresses, row)
			return nil
		},
		remove: func(_ Adapter, row Address) error {
			a.Addresses = slices.DeleteFunc(a.Addresses, func(x Address) bool { return x.IP == row.IP })
			return nil
		},
		persisted: func(Adapter, Address) error { return nil },
		dir:       t.TempDir(),
	}
	return m, config.Config{SchemaVersion: 1, Enabled: true, Rules: []config.Rule{r}}, a
}

func TestPreflight(t *testing.T) {
	for _, scenario := range []string{"missing", "down", "DHCP", "DAD disabled", "route", "other adapter", "manual missing", "wrong subnet"} {
		t.Run(scenario, func(t *testing.T) {
			m, c, a := fixture(t)
			switch scenario {
			case "missing":
				a.ID = "missing"
			case "down":
				a.Up = false
			case "DHCP":
				a.DHCP = true
			case "DAD disabled":
				a.dadEnabled = false
			case "route":
				a.Index++
			case "other adapter":
				m.list = func() ([]Adapter, error) {
					return []Adapter{*a, {Index: 10, Addresses: []Address{{IP: netip.MustParseAddr(c.Rules[0].SourceIP)}}}}, nil
				}
			case "manual missing":
				c.Rules[0].ManageAddress = false
			case "wrong subnet":
				c.Rules[0].SourceIP = "192.168.2.250"
			}
			_, err := m.apply(c)
			assert.Error(t, err)
			assert.Len(t, a.Addresses, 1, "must reject before mutation")
		})
	}
}

func TestReusedAddress(t *testing.T) {
	m, c, a := fixture(t)
	a.Name = "PLC LAN"
	row := Address{IP: netip.MustParseAddr(c.Rules[0].SourceIP), PrefixLength: 24, SkipAsSource: true, State: "Preferred"}
	a.Addresses = append(a.Addresses, row)
	rollback, err := m.apply(c)
	require.NoError(t, err)
	require.NoError(t, rollback())
	require.NoError(t, m.cleanup())
	require.Len(t, a.Addresses, 2, "existing secondary must survive cleanup")
	for _, state := range []string{"Tentative", "Duplicate", "Deprecated", "Unknown"} {
		a.Addresses[1].State = state
		assert.Error(t, m.validate(c))
	}
	a.Addresses[1] = row
	a.Addresses[1].SkipAsSource = false
	assert.Error(t, m.validate(c))
	a.Addresses[1] = row
	assert.NoError(t, m.validate(c))
}

func TestOwnership(t *testing.T) {
	for _, scenario := range []string{"remove", "replaced", "rollback", "DAD collision", "primary changed", "persistent failure", "second add failed"} {
		t.Run(scenario, func(t *testing.T) {
			m, c, a := fixture(t)
			original := slices.Clone(a.Addresses)
			add := m.add
			switch scenario {
			case "DAD collision":
				m.add = func(adapter Adapter, row Address) error {
					require.NoError(t, add(adapter, row))
					a.Addresses[1].State = "Duplicate"
					return nil
				}
			case "primary changed":
				m.primary = func(netip.Addr, uint32) (netip.Addr, error) { return a.Addresses[len(a.Addresses)-1].IP, nil }
			case "persistent failure":
				m.persisted = func(Adapter, Address) error { return errors.New("no persistent address") }
			case "second add failed":
				second := c.Rules[0]
				second.SourceIP = "192.168.1.251"
				second.Name = "other"
				second.Destination = "192.168.1.1"
				c.Rules = append(c.Rules, second)
				m.add = func(adapter Adapter, row Address) error {
					if len(a.Addresses) == 2 {
						return errors.New("second create failed")
					}
					return add(adapter, row)
				}
			}
			rollback, err := m.apply(c)
			switch scenario {
			case "remove":
				require.NoError(t, err)
				require.Len(t, a.Addresses, 2, "secondary created")
				assert.True(t, a.Addresses[1].SkipAsSource, "secondary excluded from automatic selection")
				require.NoError(t, m.cleanup())
				require.NoError(t, m.cleanup())
			case "replaced":
				require.NoError(t, err)
				a.Addresses[1].Created++
				require.Error(t, m.cleanup())
				assert.Len(t, a.Addresses, 2, "replacement must remain")
				return
			case "rollback":
				require.NoError(t, err)
				require.NoError(t, rollback())
			default:
				require.Error(t, err)
			}
			assert.Equal(t, original, a.Addresses, "restore original primary unchanged")
		})
	}
}

func TestWANProtection(t *testing.T) {
	for _, scenario := range []string{"PLC default", "split route", "WAN drift", "lost route", "lookup failed"} {
		t.Run(scenario, func(t *testing.T) {
			m, c, a := fixture(t)
			changed := false
			m.exits = func() ([]Exit, error) {
				if scenario == "lookup failed" {
					return nil, errors.New("no route table")
				}
				if scenario == "lost route" {
					return nil, nil
				}
				rows := []Exit{{Index: 7, Prefix: "0.0.0.0/0"}}
				if scenario == "PLC default" {
					rows[0].Index = a.Index
				}
				if scenario == "split route" {
					rows = append(rows, Exit{Index: a.Index, Prefix: "128.0.0.0/1"})
				}
				if len(a.Addresses) > 1 {
					changed = true
					rows[0].Index = 8
				}
				return rows, nil
			}
			_, err := m.apply(c)
			require.Error(t, err)
			assert.Equal(t, scenario == "WAN drift", changed, "unsafe topology must block before creation")
			assert.Len(t, a.Addresses, 1, "only the original address should remain")
		})
	}
}
