package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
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
		a.cfg.Theme = config.ThemeLight
		if i == 1 {
			a.cfg.Theme = config.ThemeDark
		}
		a.theme = a.cfg.Theme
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
		if r.URL.Path == "/a/sse" {
			fmt.Fprint(w, "event: keepalive\ndata: {\"event\":\"keepalive\"}\n\n")
		}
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
	setText(a.hw(idTitle), "First")
	setText(a.hw(idTopic), "a")
	setText(a.hw(idURL), server.URL)
	a.save()
	if a.page != pageHome {
		t.Fatal("first save")
	}
	a.command(idAdd, 0)
	setText(a.hw(idTitle), "Second")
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
	if a.rows[0][0].s != "First" || a.rows[1][0].s != "Second" ||
		a.heartbeats[c.Endpoint()].IsZero() || !a.heartbeats[c.Others[0].Endpoint()].IsZero() ||
		a.rows[1][3].s != a.t["waiting_heartbeat"] {
		t.Fatal("independent heartbeat or title failed", a.rows)
	}
	listControl := a.controls[idList]
	for _, idx := range []int{0, 1} {
		send(listControl.hwnd, lbSetSel, n(idx), 0)
		a.command(idList, 1)
		if a.controls[idList] != listControl || a.value(idTitle) != a.rows[idx][0].s {
			t.Fatal("selecting a subscription replaced the list or left a stale form")
		}
	}
	old := a.generation
	first := a.heartbeats[c.Endpoint()]
	beat := first.Add(5 * time.Minute)
	setText(a.hw(idTitle), "Renamed")
	a.queue(a.ctx, delivery{generation: old, index: 1, event: ntfy.Event{State: ntfy.Heartbeat, At: beat}})
	a.drain()
	if a.value(idTitle) != "Renamed" || a.rows[1][3].s != beat.Local().Format("01-02  15:04:05") || a.heartbeats[c.Endpoint()] != first {
		t.Fatal("heartbeat overwrote edit or another subscription")
	}
	a.save()
	if a.generation != old || a.rows[1][0].s != "Renamed" {
		t.Fatal("renaming broke connection")
	}
	a.command(idPause, 0)
	a.queue(a.ctx, delivery{generation: old, index: 1, event: ntfy.Event{State: ntfy.Heartbeat, At: time.Now()}})
	a.queue(a.ctx, delivery{generation: old, event: ntfy.Event{State: ntfy.Message, Body: "OTP 3333"}})
	a.drain()
	if !a.paused || len(h.Search("")) != 2 || a.heartbeats[c.Others[0].Endpoint()] != beat {
		t.Fatal("stale event after pause")
	}
}

func TestCompactControlLayout(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	h, err := history.Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	c := config.Defaults()
	c.Source = config.Source{Title: "Example", Topic: "sample", Base: "https://example.org", Protected: "placeholder"}
	a := newWindow(dir, c, h)
	if err = a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	a.width, a.height = 824, 625
	for _, dpi := range []int{96, 120, 144, 192} {
		a.dpi = dpi
		a.dropTheme()
		a.newTheme()
		for page := pageHome; page <= pageAbout; page++ {
			a.change(page)
			for id, control := range a.controls {
				r := control.area
				if r.L < 0 || r.T < 0 || r.L >= r.R || r.T >= r.B || int(r.R) > a.px(a.width) || int(r.B) > a.px(a.height) {
					t.Fatalf("dpi %d page %d control %d outside window: %+v", dpi, page, id, r)
				}
				for other, v := range a.controls {
					b := v.area
					if id < other && r.L < b.R && r.R > b.L && r.T < b.B && r.B > b.T {
						t.Fatalf("dpi %d page %d controls %d and %d overlap", dpi, page, id, other)
					}
				}
			}
		}
	}
}

func TestThemeAndLocalRulePreview(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	h, err := history.Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	a := newWindow(dir, config.Defaults(), h)
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	a.change(pageOptions)
	if !a.checked(idTheme) || a.dark != systemDark() {
		t.Fatal("automatic theme")
	}
	field, sidebar := a.controls[idHeartbeat], a.controls[pageOptions]
	setText(field.hwnd, "35")
	for _, id := range []int{pageOptions, idLang + 2, idLang + 1, idLang, idTheme + 1, idTheme + 2} {
		a.command(id, 0)
		if !a.checked(id) || a.controls[idHeartbeat] != field || a.controls[pageOptions] != sidebar || a.value(idHeartbeat) != "35" {
			t.Fatal("selection replaced controls or discarded unsaved input", id)
		}
	}
	if !a.dark || !a.checked(idTheme+2) || a.value(idHeartbeat) != "35" {
		t.Fatal("dark preview")
	}
	a.command(idCancel, 0)
	if a.dark != systemDark() || a.cfg.Theme != config.ThemeAuto {
		t.Fatal("theme preview not reverted")
	}
	a.change(pageOptions)
	a.command(idTheme+1, 0)
	a.save()
	if c, err := config.Load(dir); err != nil || c.Theme != config.ThemeLight || a.dark {
		t.Fatal("light mode was not saved")
	}
	a.command(idTheme, 0)
	a.save()
	a.change(pageRules)
	test := func(want string) {
		t.Helper()
		if got, _ := a.rulePreview(); got != want {
			t.Fatalf("preview %q, want %q", got, want)
		}
		for _, l := range a.labels {
			if l.text == want {
				return
			}
		}
		t.Fatal("preview label missing", want)
	}
	test("012345")
	setText(a.hw(idTrial), "[Shop] PIN: 0006")
	if a.dirty {
		t.Fatal("sample must not change settings")
	}
	test(a.t["no_code"])
	// Win32 multiline edits do not send EN_CHANGE for WM_SETTEXT.
	// Replace the selection as a user paste would, without touching the clipboard.
	sendMessage.Call(a.hw(idExtract), 0xc2, 1, uintptr(unsafe.Pointer(wide("PIN: ([0-9]{4,8})"))))
	test("0006")
	setText(a.hw(idAllow), "Bank")
	test(a.t["trial_filtered"])
	setText(a.hw(idAllow), "Bank,Shop")
	setText(a.hw(idExclude), "PIN")
	test(a.t["trial_filtered"])
	setText(a.hw(idExclude), "(")
	test(a.t["trial_error"])
	setText(a.hw(idExclude), "sale")
	a.applyColors(!systemDark())
	send(a.hwnd, wmSettingChange, 0, 0)
	if a.dark != systemDark() || a.value(idTrial) != "[Shop] PIN: 0006" || a.value(idAllow) != "Bank,Shop" {
		t.Fatal("system theme lost unsaved edits")
	}
	test("0006")
	if len(h.Search("")) != 0 || a.latest.Code != "" || a.clipSeq != 0 || a.cfg.Rules.Extract != "" {
		t.Fatal("trial changed live state")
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
	request, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.updates = updateState{generation: 7, busy: true, key: "downloading", cancel: cancel, release: app.Release{Tag: "v1.4.0"}}
	a.showUpdate(updateResult{generation: 7, progress: &app.Progress{Received: 4 << 20, Total: 8 << 20, Attempt: 2}})
	if !strings.Contains(a.updateStatus(), "50%") || a.controls[idInstall].caption != a.t["cancel_download"] || request.Err() != nil {
		t.Fatal("progress canceled or did not render")
	}
	a.command(idInstall, 0)
	a.showUpdate(updateResult{generation: 7, download: true, manual: true, pkg: &app.Package{}})
	if request.Err() == nil || a.updates.ready != nil || a.updates.key != "download_cancelled" || a.updates.busy {
		t.Fatal("canceled download reactivated")
	}
	for _, tc := range []struct {
		reason error
		key    string
	}{
		{context.DeadlineExceeded, "timeout_error"}, {app.ErrNetwork, "download_error"}, {app.ErrSize, "size_error"},
		{app.ErrChecksum, "checksum_error"}, {app.ErrProgram, "program_error"}, {app.ErrRedirect, "redirect_error"},
	} {
		key, detail := downloadFailure(&app.DownloadError{Err: tc.reason, File: "fixture.exe"})
		if key != tc.key || detail != "EXE" || a.t[key] == "" {
			t.Fatal("wrong diagnostic", key, detail)
		}
	}
	key, detail := downloadFailure(&app.DownloadError{File: "SHA256SUMS.txt", Err: app.ErrHTTP, Status: 503})
	if key != "http_error" || !strings.Contains(detail, "HTTP 503") || !strings.Contains(detail, "SHA256SUMS.txt") {
		t.Fatal(key, detail)
	}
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
