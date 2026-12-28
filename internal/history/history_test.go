//go:build windows

package history

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestHistory(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"1100", "2200", "3300"} {
		if err := s.Add(New("Acme", code)); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Copied(s.items[0].ID); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dir, 2)
	if err != nil || len(s.Search("acme")) != 2 || s.items[1].Code != "2200" || !s.items[0].Copied || s.items[0].Code != "3300" {
		t.Fatal("ordering or persistence")
	}
	if err = s.Resize(1); err != nil || len(s.items) != 1 {
		t.Fatal(err)
	}
	if err = s.Resize(0); err != nil {
		t.Fatal(err)
	}
	if err = s.Add(New("A", "5555")); err != nil || len(s.items) != 0 {
		t.Fatal("disabled")
	}
	if _, err = os.Stat(s.file); !os.IsNotExist(err) {
		t.Fatal("history remains")
	}
	if err = os.WriteFile(s.file, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err = Open(dir, 1); err == nil || len(s.items) != 0 {
		t.Fatal("corrupt history")
	}
}

func TestProtectedHistoryAndMigration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	old := New("Legacy-source", "183957")
	data, err := json.Marshal([]Entry{old})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	assertPrivate := func() {
		disk, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"Legacy-source", "验证码原文", "普通二维码", "Private sender"} {
			if bytes.Contains(disk, []byte(secret)) {
				t.Fatal("plaintext history")
			}
		}
	}
	assertPrivate()
	code := New("Private sender", "0217")
	code.Body = "  【银行】验证码原文 0217\r\nOK  "
	msg := New("Private sender", "")
	msg.Body = "普通二维码，不是登录请求。"
	for _, e := range []Entry{code, msg} {
		if err = s.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Copied(code.ID); err != nil {
		t.Fatal(err)
	}
	assertPrivate()
	s, err = Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	all := s.Search("")
	if len(all) != 3 || all[0].Body != msg.Body || all[0].Code != "" || all[1].Body != code.Body || !all[1].Copied || all[2].Code != old.Code || len(s.Search("原文")) != 1 {
		t.Fatal("roundtrip, search or migration failed")
	}
	if err = s.Resize(0); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("protected history still exists")
	}
}
func TestUnreadableHistoryIsNotReplaced(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	bad := []byte(`{"version":2,"dpapi":["unreadable"]}`)
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir, 50)
	if err == nil || s.Add(New("Test", "9000")) == nil {
		t.Fatal("missing protection for unreadable history")
	}
	saved, _ := os.ReadFile(path)
	if !bytes.Equal(saved, bad) {
		t.Fatal("overwrote unreadable history")
	}
	if s.Clear() != nil || s.Add(New("Test", "9000")) != nil {
		t.Fatal("explicit clear did not recover history")
	}
}
