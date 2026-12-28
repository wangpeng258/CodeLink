package config

import (
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wangpeng258/CodeLink/internal/storage"
	"github.com/wangpeng258/CodeLink/internal/verification"
)

type Source struct {
	Title string `json:"title,omitempty"`
	Topic string `json:"ntfy_topic"`
	Base  string `json:"ntfy_base_url"`
	// Ciphertext is bound to the signed-in Windows user. Never serialize plaintext.
	Protected string `json:"token_dpapi,omitempty"`
}

func (s Source) Host() string {
	u, _ := url.Parse(s.Base)
	if u == nil {
		return ""
	}
	return u.Host
}

func (s Source) Name() string {
	if s.Title != "" {
		return s.Title
	}
	return s.Host()
}

// A local label can change without interrupting a live subscription.
func (s Source) Endpoint() string {
	return strings.TrimRight(s.Base, "/") + "/" + s.Topic
}

func SameConnections(a, b []Source) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Endpoint() != b[i].Endpoint() || a[i].Protected != b[i].Protected {
			return false
		}
	}
	return true
}

const (
	ThemeAuto  = "auto"
	ThemeLight = "light"
	ThemeDark  = "dark"
)

type Config struct {
	Source
	Others           []Source           `json:"additional_sources,omitempty"`
	Heartbeat        int                `json:"heartbeat_interval"`
	Retry            int                `json:"retry_interval"`
	MaxRetries       int                `json:"max_retries"`
	Limit            int                `json:"history_limit"`
	AutoStart        bool               `json:"auto_start"`
	AutoCopy         bool               `json:"auto_copy"`
	Theme            string             `json:"theme"`
	Language         string             `json:"language"`
	ClearSeconds     int                `json:"clear_clipboard_seconds"`
	DuplicateSeconds int                `json:"duplicate_window_seconds"`
	LongToast        bool               `json:"long_toast"`
	CheckUpdates     bool               `json:"check_updates"`
	AutoInstall      bool               `json:"auto_install_updates"`
	Rules            verification.Rules `json:"rules"`
}

func Defaults() Config {
	return Config{Source: Source{Base: "https://ntfy.sh"}, Heartbeat: 30, Retry: 5, MaxRetries: 10, Limit: 50, AutoCopy: true, Language: "zh-CN", Theme: ThemeAuto, DuplicateSeconds: 60}
}

func (c *Config) UnmarshalJSON(data []byte) error {
	type plain Config
	legacy := struct {
		*plain
		Dark bool `json:"dark_mode"`
	}{plain: (*plain)(c)}
	c.Theme = ""
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	if c.Theme == "" {
		c.Theme = ThemeAuto
		if legacy.Dark {
			c.Theme = ThemeDark
		}
	}
	return nil
}
func (c Config) Sources() []Source {
	if c.Topic == "" {
		return nil
	}
	return append([]Source{c.Source}, c.Others...)
}
func (c *Config) SetSources(src []Source) {
	c.Source = Defaults().Source
	c.Others = nil
	if len(src) > 0 {
		c.Source = src[0]
		c.Others = append([]Source(nil), src[1:]...)
	}
}

var topicRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (s Source) Validate() error {
	if utf8.RuneCountInString(s.Title) > 32 || strings.IndexFunc(s.Title, unicode.IsControl) >= 0 {
		return errors.New("title_invalid")
	}
	if !topicRE.MatchString(s.Topic) {
		return errors.New("topic_invalid")
	}
	u, err := url.Parse(s.Base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.ContainsAny(s.Base, "?#\\\r\n") || len(s.Base) > 1024 {
		return errors.New("url_invalid")
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return errors.New("url_invalid")
		}
	}
	local := net.ParseIP(u.Hostname()).IsLoopback() || strings.EqualFold(u.Hostname(), "localhost")
	if u.Scheme != "https" && !(u.Scheme == "http" && local && s.Protected == "") {
		return errors.New("url_invalid")
	}
	return nil
}
func (c Config) Validate() error {
	if c.Theme != ThemeAuto && c.Theme != ThemeLight && c.Theme != ThemeDark {
		return errors.New("theme_invalid")
	}
	if c.Heartbeat < 1 || c.Heartbeat > 3600 || c.Retry < 1 || c.Retry > 3600 || c.MaxRetries < 0 || c.MaxRetries > 999 || c.Limit < 0 || c.Limit > 1000 || c.ClearSeconds < 0 || c.ClearSeconds > 86400 || c.DuplicateSeconds < 0 || c.DuplicateSeconds > 86400 {
		return errors.New("range_invalid")
	}
	if c.Language != "zh-CN" && c.Language != "en-US" && c.Language != "zh-TW" {
		return errors.New("lang_invalid")
	}
	if c.Topic == "" && (c.Source != Defaults().Source || len(c.Others) != 0) {
		return errors.New("topic_invalid")
	}
	if len(c.Others) >= 16 {
		return errors.New("too_many")
	}
	seen := map[string]bool{}
	for _, s := range c.Sources() {
		if err := s.Validate(); err != nil {
			return err
		}
		k := s.Endpoint()
		if seen[k] {
			return errors.New("exists")
		}
		seen[k] = true
	}
	_, err := c.Rules.Compile()
	return err
}
func (c Config) Save(dir string) error {
	if err := c.Validate(); err != nil {
		return err
	}
	return storage.Write(filepath.Join(dir, "config.json"), c)
}

// Load never activates a partially decoded subscription. A corrupt file is
// preserved until the user explicitly saves new settings.
func Load(dir string) (Config, error) {
	c := Defaults()
	err := storage.Read(filepath.Join(dir, "config.json"), &c)
	if errors.Is(err, os.ErrNotExist) {
		return c, c.Save(dir)
	}
	if err == nil {
		if c.AutoInstall {
			c.CheckUpdates = true
		}
		err = c.Validate()
	}
	if err != nil {
		return Defaults(), err
	}
	return c, nil
}
