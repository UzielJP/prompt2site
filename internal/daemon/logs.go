package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type logEntry struct {
	TS  string `json:"ts"`
	Msg string `json:"msg"`
}

// logStore guarda los últimos eventos por sitio (memoria + archivo JSONL).
// Nunca se loguean tokens (los mensajes provienen de nuestro código, que no
// incluye tokens por diseño; AGENTS.md).
type logStore struct {
	mu     sync.Mutex
	dir    string
	max    int
	events map[string][]logEntry
}

func newLogStore(dir string, max int) *logStore {
	return &logStore{dir: dir, max: max, events: make(map[string][]logEntry)}
}

func (l *logStore) key(site string) string {
	if site == "" {
		return "_daemon"
	}
	return site
}

func (l *logStore) add(site, msg string) {
	entry := logEntry{TS: time.Now().Format(time.RFC3339), Msg: msg}
	key := l.key(site)
	l.mu.Lock()
	ev := append(l.events[key], entry)
	if len(ev) > l.max {
		ev = ev[len(ev)-l.max:]
	}
	l.events[key] = ev
	l.mu.Unlock()

	if l.dir == "" {
		return
	}
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(l.dir, key+".jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	json.NewEncoder(f).Encode(entry)
}

func (l *logStore) get(site string) []logEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	ev := l.events[l.key(site)]
	out := make([]logEntry, len(ev))
	copy(out, ev)
	return out
}
