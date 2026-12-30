package config

import (
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func policy() Config {
	return Config{1, true, []Rule{{"PLC", true, "{12345678-1234-1234-1234-123456789abc}", "192.168.1.0/24", "192.168.1.250", 24, []string{"tcp", "udp"}, true, true}}}
}

func TestPolicy(t *testing.T) {
	for name, edit := range map[string]func(*Config){
		"empty":     func(c *Config) { c.Rules = nil },
		"schema":    func(c *Config) { c.SchemaVersion++ },
		"cidr":      func(c *Config) { c.Rules[0].Destination = "192.168.1.1/24" },
		"v6":        func(c *Config) { c.Rules[0].Destination = "::/0" },
		"source":    func(c *Config) { c.Rules[0].SourceIP = "bad" },
		"broadcast": func(c *Config) { c.Rules[0].SourceIP = "192.168.1.255" },
		"duplicate": func(c *Config) { c.Rules = append(c.Rules, c.Rules[0]) },
		"strict":    func(c *Config) { c.Rules[0].Strict = false },
		"adapter":   func(c *Config) { c.Rules[0].InterfaceID = "Ethernet" },
		"protocol":  func(c *Config) { c.Rules[0].Protocols = []string{"icmp"} },
	} {
		t.Run(name, func(t *testing.T) { c := policy(); edit(&c); require.Error(t, Validate(c)) })
	}
	c := policy()
	exact := c.Rules[0]
	exact.Name = "exact"
	exact.Protocols = []string{"tcp"}
	exact.Destination = "192.168.1.1"
	c.Rules = append(c.Rules, exact)
	require.NoError(t, Validate(c))
	for proto, want := range map[string]string{"tcp": "exact", "udp": "PLC"} {
		r, ok := c.Match(netip.MustParseAddr("::ffff:192.168.1.1"), proto)
		require.True(t, ok, "mapped IPv4 matches")
		require.Equal(t, want, r.Name, "longest prefix per protocol")
	}
}

func TestStore(t *testing.T) {
	dir := t.TempDir()
	check := func(string) error { return nil }
	file := filepath.Join(dir, current)
	_, err := read(dir, current, check)
	require.ErrorIs(t, err, os.ErrNotExist)
	for _, data := range []string{"", "{", "{}", "null", "{}{}", "`bad`"} {
		require.NoError(t, os.WriteFile(file, []byte(data), 0600))
		_, err := read(dir, current, check)
		require.Error(t, err)
	}
	c := policy()
	require.ErrorIs(t, save(dir, c, func(string) error { return os.ErrPermission }), os.ErrPermission)
	require.NoError(t, save(dir, c, check))
	other := policy()
	other.Rules[0].SourceIP = "192.168.1.249"
	require.NoError(t, save(dir, other, check))
	got, err := read(dir, previous, check)
	require.NoError(t, err)
	require.Equal(t, c, got, "previous config is intact")
	require.NoError(t, save(dir, got, check))
	got, err = read(dir, current, check)
	require.NoError(t, err)
	require.Equal(t, c, got, "restored snapshot")
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, append(data, ' '), 0600))
	_, err = read(dir, current, check)
	require.ErrorContains(t, err, "checksum")
	require.NoError(t, os.WriteFile(file, []byte("{}"), 0600))
	_, err = read(dir, current, check)
	require.Error(t, err)
	require.Error(t, replace(dir, []byte("bad")))
	require.NoError(t, save(dir, Config{SchemaVersion: 1}, check))
	got, err = read(dir, current, check)
	require.NoError(t, err)
	require.False(t, got.Enabled, "pause persists")
}
