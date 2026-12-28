package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/wangpeng258/CodeLink/internal/clipboard"
	"github.com/wangpeng258/CodeLink/internal/config"
	"github.com/wangpeng258/CodeLink/internal/history"
	"github.com/wangpeng258/CodeLink/internal/i18n"
	"github.com/wangpeng258/CodeLink/internal/ntfy"
)

func TestNativePages(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if unsafe.Sizeof(trayData{}) != 976 || unsafe.Sizeof(windowClass{}) != 80 || unsafe.Sizeof(message{}) != 48 {
		t.Fatal("unexpected Win32 ABI")
	}
	dir := t.TempDir()
	h, err := history.Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	c := config.Defaults()
	a := newWindow(dir, c, h)
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	a.change(pageSources)
	if a.value(idURL) != c.Base || a.value(idTopic) != "" {
		t.Fatal("first run")
	}
	setText(a.hw(idTopic), "test")
	a.layout()
	if a.value(idTopic) != "test" {
		t.Fatal("lost input after layout")
	}
	entry := history.New("Example", "1234")
	if err = h.Add(entry); err != nil {
		t.Fatal(err)
	}
	a.latest = entry
	for i, lang := range i18n.Languages {
		a.cfg.Language = lang
		a.cfg.Dark = i == 1
		a.t = i18n.Load(lang)
		a.dropTheme()
		a.newTheme()
		for p := pageHome; p <= pageAbout; p++ {
			a.change(p)
			for id, c := range a.controls {
				if c.hwnd == 0 || c.area.L < 0 || c.area.T < 0 || int(c.area.R) > a.px(a.width)+1 || int(c.area.B) > a.px(a.height)+1 {
					t.Fatalf("invalid control: page %d id %d", p, id)
				}
			}
			if p == pageHistory {
				setText(a.hw(idSearch), "nothing")
				if len(a.entries) != 0 {
					t.Error("search filter")
				}
				setText(a.hw(idSearch), "123")
				if len(a.entries) != 1 {
					t.Error("search reset")
				}
				if i == 0 {
					if err = h.Add(history.New("Another", "1235")); err != nil {
						t.Fatal(err)
					}
					a.layout()
					if a.selection() != 1 {
						t.Fatal("incoming code changed the selection")
					}
					if err = h.Resize(0); err != nil {
						t.Fatal(err)
					}
					if err = h.Resize(50); err != nil {
						t.Fatal(err)
					}
					if err = h.Add(entry); err != nil {
						t.Fatal(err)
					}
				}
			}
			if p == pageOptions {
				if a.value(idHeartbeat) != "30" || a.value(idLimit) != "50" {
					t.Fatal("numeric edit initialization")
				}
				a.command(idAutoCopy, 0)
				if a.checked(idAutoCopy) {
					t.Error("toggle")
				}
				a.command(idLang+1, 0)
				if a.lang != "en-US" {
					t.Error("language")
				}
			}
		}
	}
}

func TestTwoSubscriptionsAndPause(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := map[string]string{"/a/sse": "1111", "/b/sse": "2222"}[r.URL.Path]
		if code == "" {
			t.Error("unexpected path")
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for range 2 {
			fmt.Fprintf(w, "data: {\"event\":\"message\",\"id\":\"same\",\"message\":\"[Test] OTP %s\"}\n\n", code)
		}
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	dir := t.TempDir()
	h, err := history.Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	c := config.Defaults()
	c.AutoCopy = false
	c.DuplicateSeconds = 0
	a := newWindow(dir, c, h)
	if err = a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.workers.Wait(); a.dropTheme(); active = nil }()
	a.change(pageSources)
	setText(a.hw(idTopic), "a")
	setText(a.hw(idURL), server.URL)
	a.save()
	if a.page != pageHome {
		t.Fatal("first save")
	}
	a.command(idAdd, 0)
	setText(a.hw(idTopic), "b")
	setText(a.hw(idURL), server.URL)
	a.save()
	deadline := time.Now().Add(5 * time.Second)
	for len(h.Search("")) < 2 && time.Now().Before(deadline) {
		a.drain()
		time.Sleep(time.Millisecond * 10)
	}
	a.drain()
	if len(h.Search("")) != 2 || len(h.Search("1111")) != 1 || len(h.Search("2222")) != 1 || a.latest.Copied {
		t.Fatal("missing or duplicate code")
	}
	if c, err = config.Load(dir); err != nil || len(c.Sources()) != 2 {
		t.Fatal("settings not persisted")
	}
	old := a.generation
	a.command(idPause, 0)
	a.queue(a.ctx, delivery{generation: old, event: ntfy.Event{State: ntfy.Message, Body: "OTP 3333"}})
	a.drain()
	if !a.paused || len(h.Search("")) != 2 {
		t.Fatal("stale event after pause")
	}
}

// Only disposable GitHub-hosted runners opt in. Never change the developer's clipboard.
func TestHostedClipboard(t *testing.T) {
	if os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" || os.Getenv("CODELINK_TEST_CLIPBOARD") != "1" {
		t.Skip("hosted runner only")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	h, err := history.Open(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	a := newWindow(dir, config.Defaults(), h)
	if err = a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	one, ok := clipboard.Copy(a.hwnd, "0123")
	if !ok || one == 0 {
		t.Fatal("clipboard rejected first copy")
	}
	two, ok := clipboard.Copy(a.hwnd, "4321")
	if !ok || two == one {
		t.Fatal("clipboard sequence did not change")
	}
	available := user32.NewProc("IsClipboardFormatAvailable")
	generation := user32.NewProc("GetClipboardSequenceNumber")
	owner := user32.NewProc("GetClipboardOwner")
	clipboard.Clear(a.hwnd, one)
	if ok, _, _ := available.Call(13); ok == 0 {
		t.Fatal("stale timer erased new code")
	}
	clipboard.Clear(a.hwnd, two)
	if ok, _, _ := available.Call(13); ok != 0 {
		current, _, _ := generation.Call()
		windowOwner, _, _ := owner.Call()
		t.Fatalf("code not cleared: same generation=%t same owner=%t", uint32(current) == two, windowOwner == a.hwnd)
	}
}
