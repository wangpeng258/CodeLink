package history

import (
	"os"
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
	if err != nil || len(s.Search("acme")) != 2 || len(s.Search("11")) != 0 || !s.items[0].Copied || s.items[0].Code != "3300" {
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
