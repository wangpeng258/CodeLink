package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	c, err := Load(dir)
	if err != nil || !reflect.DeepEqual(c, Defaults()) {
		t.Fatal(err)
	}
	c.SetSources([]Source{{Base: "https://example.org", Topic: "one"}, {Base: "https://example.org", Topic: "two"}})
	c.Limit = 0
	if err = c.Save(dir); err != nil {
		t.Fatal(err)
	}
	d, err := Load(dir)
	if err != nil || !reflect.DeepEqual(d, c) {
		t.Fatal("round trip")
	}
	for _, bad := range []string{`{`, `{"ntfy_topic":"ok","heartbeat_interval":-1}`, `null`} {
		if err = os.WriteFile(filepath.Join(dir, "config.json"), []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		d, err = Load(dir)
		if err == nil || !reflect.DeepEqual(d, Defaults()) {
			t.Fatal("partial config active")
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []Source{{Base: "http://host", Topic: "a"}, {Base: "https://x#frag", Topic: "a"}, {Base: "https://user:pass@host", Topic: "a"}, {Base: "https://host", Topic: "a/b"}, {Base: "http://localhost", Topic: "a", Protected: "x"}} {
		if s.Validate() == nil {
			t.Error(s.Base)
		}
	}
}
