// Package history stores newest-first SMS records. Only protected data is
// written, including when loading and migrating the original code-only array.
package history

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wangpeng258/CodeLink/internal/storage"
)

type Entry struct {
	ID     string    `json:"id"`
	Sender string    `json:"sender"`
	Code   string    `json:"code"`
	Body   string    `json:"body,omitempty"`
	At     time.Time `json:"received_at"`
	Copied bool      `json:"copied"`
}

func New(sender, code string) Entry {
	var id [16]byte
	rand.Read(id[:])
	return Entry{ID: hex.EncodeToString(id[:]), Sender: sender, Code: code, At: time.Now()}
}

func (e Entry) valid() bool {
	validCode := len(e.Code) >= 4 && len(e.Code) <= 8 && strings.Trim(e.Code, "0123456789") == ""
	return !e.At.IsZero() && e.ID != "" && len(e.Sender) <= 192 && len(e.Body) <= 128<<10 &&
		(validCode || (e.Code == "" && e.Body != "" && !e.Copied))
}

const maxBytes = 16 << 20

var errInvalid = errors.New("invalid or inaccessible SMS history")

type document struct {
	Version int      `json:"version"`
	Records []string `json:"dpapi"`
}
type Store struct {
	file      string
	items     []Entry
	protected []string
	limit     int
	locked    bool // never overwrite existing data if the current user cannot read it
}

func Open(dir string, limit int) (*Store, error) {
	s := &Store{file: filepath.Join(dir, "history.json"), limit: limit}
	if limit == 0 {
		return s, s.Clear()
	}
	var raw json.RawMessage
	err := storage.ReadLimit(s.file, &raw, maxBytes+(64<<10))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err == nil {
		err = s.decode(bytes.TrimSpace(raw))
	}
	if err != nil {
		s.items = nil
		s.protected = nil
		s.locked = true
	}
	return s, err
}
func (s *Store) decode(raw []byte) error {
	if len(raw) == 0 {
		return errInvalid
	}
	legacy := raw[0] == '['
	if legacy {
		if err := json.Unmarshal(raw, &s.items); err != nil {
			return errInvalid
		}
	} else {
		var doc document
		if err := json.Unmarshal(raw, &doc); err != nil || doc.Version != 2 || len(doc.Records) > 1000 {
			return errInvalid
		}
		s.protected = doc.Records
		for _, rec := range doc.Records {
			b, err := storage.Unseal(rec)
			if err != nil {
				return errInvalid
			}
			var e Entry
			err = json.Unmarshal(b, &e)
			clear(b)
			if err != nil {
				return errInvalid
			}
			s.items = append(s.items, e)
		}
	}
	for _, e := range s.items {
		if !e.valid() || legacy && e.Body != "" {
			return errInvalid
		}
	}
	if legacy {
		for _, e := range s.items[:min(len(s.items), s.limit)] {
			rec, err := protect(e)
			if err != nil {
				return err
			}
			s.protected = append(s.protected, rec)
		}
		s.items = slices.Clone(s.items[:len(s.protected)])
		return s.flush()
	}
	if len(s.items) > s.limit {
		return s.Resize(s.limit)
	}
	return nil
}
func protect(e Entry) (string, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	defer clear(b)
	return storage.Seal(b)
}
func (s *Store) flush() error {
	if s.locked {
		return errInvalid
	}
	// Bound disk use for unusually large messages on self-hosted servers.
	total := 0
	for i, rec := range s.protected {
		total += len(rec)
		if total > maxBytes || i >= s.limit {
			s.items = slices.Clone(s.items[:i])
			s.protected = slices.Clone(s.protected[:i])
			break
		}
	}
	return storage.Write(s.file, document{Version: 2, Records: s.protected})
}
func (s *Store) Resize(n int) error {
	s.limit = n
	if n == 0 {
		return s.Clear()
	}
	if len(s.items) > n {
		return s.flush()
	}
	return nil
}
func (s *Store) Clear() error {
	err := os.Remove(s.file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	s.items = nil
	s.protected = nil
	s.locked = false
	return nil
}
func (s *Store) Add(e Entry) error {
	if s.limit == 0 {
		return nil
	}
	if s.locked || !e.valid() {
		return errInvalid
	}
	rec, err := protect(e)
	if err != nil {
		return err
	}
	s.items = append([]Entry{e}, s.items...)
	s.protected = append([]string{rec}, s.protected...)
	return s.flush()
}
func (s *Store) Copied(id string) error {
	for i, e := range s.items {
		if e.ID != id || e.Copied || e.Code == "" {
			continue
		}
		e.Copied = true
		rec, err := protect(e)
		if err != nil {
			return err
		}
		s.items[i] = e
		s.protected[i] = rec
		return s.flush()
	}
	return nil
}
func (s *Store) Search(q string) []Entry {
	q = strings.ToLower(strings.TrimSpace(q))
	var found []Entry
	for _, e := range s.items {
		if q == "" || strings.Contains(strings.ToLower(e.Sender), q) || strings.Contains(e.Code, q) || strings.Contains(e.At.Format("2006-01-02 15:04:05"), q) || strings.Contains(strings.ToLower(e.Body), q) {
			found = append(found, e)
		}
	}
	return found
}
