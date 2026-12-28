package history

import (
	"crypto/rand"
	"encoding/hex"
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
	At     time.Time `json:"received_at"`
	Copied bool      `json:"copied"`
}

func New(sender, code string) Entry {
	var id [16]byte
	rand.Read(id[:])
	return Entry{ID: hex.EncodeToString(id[:]), Sender: sender, Code: code, At: time.Now()}
}

type Store struct {
	file  string
	items []Entry
	limit int
}

func Open(dir string, limit int) (*Store, error) {
	s := &Store{file: filepath.Join(dir, "history.json"), limit: limit}
	if limit == 0 {
		return s, s.Clear()
	}
	err := storage.Read(s.file, &s.items)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		s.items = nil
		return s, err
	}
	for _, e := range s.items {
		if e.At.IsZero() || e.ID == "" || len(e.Code) < 4 || len(e.Code) > 8 || strings.Trim(e.Code, "0123456789") != "" || len(e.Sender) > 192 {
			s.items = nil
			return s, errors.New("invalid history")
		}
	}
	if len(s.items) > limit {
		err = s.Resize(limit)
	}
	return s, err
}
func (s *Store) flush() error { return storage.Write(s.file, s.items) }
func (s *Store) Resize(n int) error {
	s.limit = n
	if n == 0 {
		return s.Clear()
	}
	if len(s.items) > n {
		s.items = slices.Clone(s.items[:n])
		return s.flush()
	}
	return nil
}
func (s *Store) Clear() error {
	s.items = nil
	err := os.Remove(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
func (s *Store) Add(e Entry) error {
	if s.limit == 0 {
		return nil
	}
	s.items = append([]Entry{e}, s.items[:min(len(s.items), s.limit-1)]...)
	return s.flush()
}
func (s *Store) Copied(id string) error {
	for i := range s.items {
		if s.items[i].ID == id && !s.items[i].Copied {
			s.items[i].Copied = true
			return s.flush()
		}
	}
	return nil
}
func (s *Store) Search(q string) []Entry {
	q = strings.ToLower(strings.TrimSpace(q))
	var found []Entry
	for _, e := range s.items {
		if q == "" || strings.Contains(strings.ToLower(e.Sender), q) || strings.Contains(e.Code, q) || strings.Contains(e.At.Format("2006-01-02 15:04:05"), q) {
			found = append(found, e)
		}
	}
	return found
}
