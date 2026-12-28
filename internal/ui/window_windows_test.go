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

	"github.com/wangpeng258/CodeLink/internal/app"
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
				a.command(idAutoInstall, 0)
				if !a.checked(idAutoInstall) || !a.checked(idUpdateAuto) {
					t.Fatal("automatic installation requires updates")
				}
				a.command(idUpdateAuto, 0)
				if a.checked(idAutoInstall) || a.checked(idUpdateAuto) {
					t.Fatal("disabling update checks must disable installation")
				}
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

func TestOriginalMessagesAndSelection(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	h, err := history.Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	c := config.Defaults()
	c.AutoCopy = false
	a := newWindow(dir, c, h)
	if err = a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	a.change(pageHome)
	one := history.New("Test", "0123")
	one.Body = "【示例】验证码 0123\n请勿泄露"
	a.receive(one, false)
	if capture(a.hw(idBody)) != "【示例】验证码 0123\r\n请勿泄露" {
		t.Fatal("missing full message")
	}
	other := history.New("Test", "")
	other.Body = "收到会员码，请妥善保管。"
	a.receive(other, false)
	if a.latest.Code != "0123" || capture(a.hw(idBody)) != other.Body {
		t.Fatal("non-code SMS changed the current code or was not shown")
	}
	a.change(pageHistory)
	if ok, _, _ := user32.NewProc("IsWindowEnabled").Call(a.hw(idCopyRow)); ok != 0 {
		t.Fatal("copy enabled for a non-code SMS")
	}
	send(a.hw(idList), lbSetSel, 1, 0)
	a.command(idList, 1)
	if a.value(idBody) != one.Body {
		t.Fatal("selection failed")
	}
	setText(a.hw(idSearch), "会员")
	if len(a.entries) != 1 || a.value(idBody) != other.Body {
		t.Fatal("body search failed")
	}
	setText(a.hw(idSearch), "absent")
	if len(a.entries) != 0 || a.value(idBody) != a.t["no_results"] {
		t.Fatal("stale body after empty search")
	}
	c.Limit = 0
	if !a.commit(c) {
		t.Fatal("disable history")
	}
	a.change(pageHome)
	a.receive(one, false)
	if len(h.Search("")) != 0 || a.value(idBody) != a.t["disabled"] {
		t.Fatal("history did not stay disabled")
	}
}

func TestUpdateDeferralAndCancellation(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	h, err := history.Open(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	a := newWindow(dir, config.Defaults(), h)
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	a.change(pageAbout)
	// Empty placeholder only. No release request or executable installation.
	pkg := &app.Package{}
	a.updates.ready = pkg
	if a.autoRestart() {
		t.Fatal("automatic installation must be opt-in")
	}
	a.cfg.AutoInstall, a.cfg.CheckUpdates, a.dirty = true, true, true
	if a.autoRestart() {
		t.Fatal("lost unsaved edits")
	}
	a.dirty, a.paused = false, true
	if a.autoRestart() {
		t.Fatal("restarted while paused")
	}
	a.paused, a.cfg.ClearSeconds, a.clipSeq = false, 30, 1
	if a.autoRestart() {
		t.Fatal("restarted before clipboard cleanup")
	}
	stale := updateResult{generation: a.updates.generation, download: true, pkg: pkg}
	a.cfg.AutoInstall, a.cfg.CheckUpdates = false, false
	a.scheduleUpdates()
	a.showUpdate(stale)
	if a.updates.ready != nil || a.updates.busy || a.updates.key != "" {
		t.Fatal("accepted a stale download after disabling updates")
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
	info := history.New("Example", "")
	info.Body = "到店请出示会员码。"
	a.receive(info, false)
	a.receive(history.New("Example", "0123"), true)
	if current, _, _ := generation.Call(); uint32(current) != two {
		t.Fatal("incoming non-code or duplicate SMS modified the clipboard")
	}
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
