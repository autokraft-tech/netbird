//go:build nexbird

package binding

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/netbirdio/netbird/nex/config"
)

var journal struct {
	sync.Mutex
	last   map[string]time.Time
	reason string
	state  string
}

func record(state string, f flow, err error) {
	journal.Lock()
	defer journal.Unlock()
	now := time.Now()
	level := "info"
	reason := ""
	event := "state"
	if f.protocol != "" {
		event = "dial"
		level = "debug"
	}
	if err != nil {
		reason = err.Error()
		level = "error"
	}
	key := state + "|" + f.rule.Name + "|" + f.protocol
	if now.Sub(journal.last[key]) < 5*time.Second && (event != "state" || state == journal.state) {
		return
	}
	if journal.last == nil || len(journal.last) > 1024 {
		journal.last = make(map[string]time.Time)
	}
	journal.last[key] = now
	if reason != "" {
		journal.reason = reason
	}
	entry := map[string]any{"time": now.UTC(), "module": "NexBird", "level": level, "event": event, "state": state, "error": reason}
	if f.protocol != "" {
		entry["rule"] = f.rule.Name
		entry["interface_id"] = f.rule.InterfaceID
		entry["destination"] = f.dst.Addr()
		entry["port"] = f.dst.Port()
		entry["protocol"] = f.protocol
		entry["expected"] = f.rule.SourceIP
		entry["actual"] = f.actual
	}
	if event == "state" || err != nil {
		journal.state = state
	}
	if err := writeRecord(entry, journal.state, journal.reason); err != nil {
		log.Debugf("NexBird: write diagnostics: %v", err)
	}
}

func writeRecord(entry map[string]any, state, reason string) error {
	if err := config.CheckDir(); err != nil {
		return err
	}
	path := filepath.Join(config.Dir, "status.json")
	b, err := json.Marshal(map[string]string{"state": state, "error": reason})
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", b, 0600); err != nil {
		return err
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return err
	}
	path = filepath.Join(config.Dir, "logs", "gateway.log")
	if info, err := os.Stat(path); err == nil && info.Size() >= 4<<20 {
		if err := os.Rename(path, path+".1"); err != nil {
			return err
		}
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	return errors.Join(json.NewEncoder(file).Encode(entry), file.Close())
}
