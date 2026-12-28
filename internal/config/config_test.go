package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

func TestLegacyAppearanceAndSubscriptionTitles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if Defaults().Theme != ThemeAuto {
		t.Fatal("first launch must follow Windows")
	}
	for _, tc := range []struct{ data, want string }{
		{`{"dark_mode":true,"global_hotkey":true}`, ThemeDark},
		{`{"dark_mode":false}`, ThemeAuto},
		{`{"theme":"light","dark_mode":true}`, ThemeLight},
		{`{"theme":"auto","dark_mode":true}`, ThemeAuto},
	} {
		if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		c, err := Load(dir)
		if err != nil || c.Theme != tc.want {
			t.Fatal(c.Theme, tc.want, err)
		}
		src := []Source{{Title: "工作", Topic: "work", Base: "https://example.org"}, {Topic: "home", Base: "https://home.example.org"}}
		c.SetSources(src)
		if err := c.Save(dir); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil || strings.Contains(string(b), "global_hotkey") || strings.Contains(string(b), "dark_mode") {
			t.Fatal("obsolete settings persisted")
		}
		saved, err := Load(dir)
		if err != nil || !reflect.DeepEqual(c, saved) || saved.Name() != "工作" || saved.Others[0].Name() != "home.example.org" {
			t.Fatal("title / theme round trip", err)
		}
		src[0].Title = "Work"
		if !SameConnections(src, saved.Sources()) {
			t.Fatal("title-only change restarted streams")
		}
		src[1].Topic = "another"
		if SameConnections(src, saved.Sources()) {
			t.Fatal("topic change not detected")
		}
	}
	c := Defaults()
	c.Topic = "x"
	for _, bad := range []string{"test\nname", strings.Repeat("字", 33)} {
		c.Title = bad
		if c.Validate() == nil {
			t.Fatal("invalid title")
		}
	}
	c.Title = ""
	c.Theme = "invalid"
	if c.Validate() == nil {
		t.Fatal("invalid theme")
	}
}
