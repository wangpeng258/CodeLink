// Package storage owns the small, per-user files used by CodeLink.
package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func Directory() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "CodeLink")
	return dir, os.MkdirAll(filepath.Join(dir, "logs"), 0700)
}

// Write the entire document to the same volume before replacing the old file.
func Write(path string, value any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".codelink-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(value)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(name, path)
}

func Read(path string, dst any) error {
	return ReadLimit(path, dst, 4<<20)
}
func ReadLimit(path string, dst any, limit int64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if int64(len(b)) > limit || bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return errors.New("invalid document")
	}
	return json.Unmarshal(b, dst)
}

// Log only fixed event names. Network errors can contain a private subscription URL.
type Event int

const (
	ConfigReset Event = iota
	HistoryReset
	SaveFailed
	ToastFailed
	TrayFailed
	Paused
	StartupFailed
	HotkeyFailed
)

var labels = [...]string{"invalid settings", "invalid history", "write failed", "toast unavailable", "tray unavailable", "retries exhausted", "startup registration failed", "hotkey unavailable"}

type Logger struct {
	Dir string
	mu  sync.Mutex
}

func (l *Logger) Record(e Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := filepath.Join(l.Dir, "logs", "app.log")
	if st, err := os.Stat(p); err == nil && st.Size() >= 256*1024 {
		if os.Rename(p, p+".1") != nil {
			return
		}
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = io.WriteString(f, time.Now().Format(time.RFC3339)+"  "+labels[e]+"\n")
}
