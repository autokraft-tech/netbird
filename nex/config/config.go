// Package config owns the standalone industrial forwarding policy.
package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Dir is the installer-protected machine policy directory.
const Dir = `C:\ProgramData\NexBird`

// Config describes one complete policy.
type Config struct {
	SchemaVersion int    `json:"schema_version"`
	Enabled       bool   `json:"enabled"`
	Rules         []Rule `json:"rules"`
}

// Rule selects a physical adapter and a dedicated source.
type Rule struct {
	Name          string   `json:"name"`
	Enabled       bool     `json:"enabled"`
	InterfaceID   string   `json:"interface_id"`
	Destination   string   `json:"destination"`
	SourceIP      string   `json:"source_ip"`
	PrefixLength  int      `json:"prefix_length"`
	Protocols     []string `json:"protocols"`
	Strict        bool     `json:"strict"`
	ManageAddress bool     `json:"manage_address"`
}

var guid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func prefix(s string) netip.Prefix {
	if a, err := netip.ParseAddr(s); err == nil && a.Is4() {
		return netip.PrefixFrom(a, 32)
	}
	p, _ := netip.ParsePrefix(s)
	return p
}

func validIP(a netip.Addr) bool {
	return a.Is4() && a.IsGlobalUnicast() && a.As4()[0] != 0 && a.As4()[0] < 224
}

func validateRule(r Rule) error {
	if !r.Strict || strings.TrimSpace(r.Name) == "" || len(r.Name) > 80 {
		return errors.New("rule requires name and strict protection")
	}
	id := r.InterfaceID
	if strings.HasPrefix(id, "{") && strings.HasSuffix(id, "}") {
		id = id[1 : len(id)-1]
	}
	if !guid.MatchString(id) {
		return errors.New("invalid adapter GUID")
	}
	p := prefix(r.Destination)
	if !validIP(p.Addr()) || p != p.Masked() || p.Bits() < 1 || p.Contains(netip.MustParseAddr("127.0.0.1")) {
		return errors.New("invalid IPv4 destination")
	}
	src, err := netip.ParseAddr(r.SourceIP)
	if err != nil || !validIP(src) || r.PrefixLength < 1 || r.PrefixLength > 32 {
		return errors.New("invalid source IPv4 or prefix")
	}
	if r.PrefixLength < 31 {
		s := netip.PrefixFrom(src, r.PrefixLength)
		if s.Masked().Addr() == src || !s.Contains(src.Next()) {
			return errors.New("source is network or broadcast")
		}
	}
	if len(r.Protocols) < 1 || len(r.Protocols) > 2 || (len(r.Protocols) == 2 && r.Protocols[0] == r.Protocols[1]) {
		return errors.New("select TCP and/or UDP")
	}
	for _, proto := range r.Protocols {
		if proto != "tcp" && proto != "udp" {
			return errors.New("invalid protocol")
		}
	}
	return nil
}

// Validate rejects ambiguous or incomplete policies before publication.
func Validate(c Config) error {
	if c.SchemaVersion != 1 || len(c.Rules) > 256 {
		return errors.New("unsupported schema or rule count")
	}
	type key struct {
		p        netip.Prefix
		protocol string
	}
	seen := make(map[key]bool)
	for i, r := range c.Rules {
		if err := validateRule(r); err != nil {
			return fmt.Errorf("rule %d: %w", i+1, err)
		}
		if !r.Enabled {
			continue
		}
		for _, proto := range r.Protocols {
			k := key{prefix(r.Destination), proto}
			if seen[k] {
				return errors.New("ambiguous destination and protocol")
			}
			seen[k] = true
		}
	}
	if c.Enabled && len(seen) == 0 {
		return errors.New("enabled policy requires active rules")
	}
	return nil
}

// Match returns the most specific enabled rule for the final address.
func (c Config) Match(dst netip.Addr, protocol string) (Rule, bool) {
	best := -1
	var result Rule
	for _, r := range c.Rules {
		if !r.Enabled || !slices.Contains(r.Protocols, protocol) {
			continue
		}
		p := prefix(r.Destination)
		if p.Bits() > best && p.Contains(dst.Unmap()) {
			best = p.Bits()
			result = r
		}
	}
	return result, best >= 0
}

const current = "forwarding.json"
const previous = "previous.json"

// Load reads the active policy. Errors always suspend forwarding.
func Load() (Config, error) { return read(Dir, current, checkPath) }

// Previous reads the last known good snapshot for explicit recovery.
func Previous() (Config, error) { return read(Dir, previous, checkPath) }

// Save publishes validated rules while the service is stopped.
func Save(c Config) error { return save(Dir, c, checkPath) }

type checker func(string) error

func read(dir, name string, check checker) (Config, error) {
	var c Config
	path := filepath.Join(dir, name)
	for _, p := range []string{dir, path} {
		if err := check(p); err != nil {
			return c, err
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	const limit = 1 << 20
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(b) > limit {
		return c, errors.New("policy read failed or exceeds limit")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF {
		return Config{}, errors.New("invalid policy JSON")
	}
	if err := Validate(c); err != nil {
		return Config{}, err
	}
	// A syntactically valid partial edit could otherwise silently shrink protection.
	if c.Enabled {
		if err := check(path + ".sha256"); err != nil {
			return Config{}, err
		}
		sum, err := os.ReadFile(path + ".sha256")
		if err != nil || string(sum) != fmt.Sprintf("%x", sha256.Sum256(b)) {
			return Config{}, errors.New("policy checksum mismatch")
		}
	}
	return c, nil
}

func save(dir string, c Config, check checker) error {
	if err := Validate(c); err != nil {
		return err
	}
	if err := check(dir); err != nil {
		return err
	}
	if old, err := read(dir, current, check); err == nil && old.Enabled {
		if err := publish(filepath.Join(dir, previous), old); err != nil {
			return err
		}
	}
	return publish(filepath.Join(dir, current), c)
}

func publish(path string, c Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if c.Enabled {
		if err := replace(path+".sha256", []byte(fmt.Sprintf("%x", sha256.Sum256(b)))); err != nil {
			return err
		}
	}
	return replace(path, b)
}

func replace(path string, b []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".policy-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(f.Name()))
		}
	}()
	if filepath.Dir(path) == Dir {
		err = protect(f.Name())
	}
	if err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
