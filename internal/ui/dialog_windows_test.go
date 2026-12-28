package ui

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/wangpeng258/CodeLink/internal/config"
	"github.com/wangpeng258/CodeLink/internal/history"
	"github.com/wangpeng258/CodeLink/internal/i18n"
)

func TestDialogOrigin(t *testing.T) {
	for _, tc := range []struct {
		name        string
		owner, work rect
		want        point
	}{
		{"off centre", rect{100, 50, 1000, 750}, rect{0, 0, 1920, 1040}, point{350, 300}},
		{"left monitor", rect{-1680, 80, -780, 780}, rect{-1920, 0, 0, 1040}, point{-1430, 330}},
		{"top monitor", rect{60, -1050, 1060, -350}, rect{0, -1080, 1920, 0}, point{360, -800}},
		{"partially outside", rect{-720, -480, 180, 220}, rect{24, 10, 1920, 1040}, point{24, 10}},
		{"taskbar", rect{1500, 790, 2400, 1490}, rect{0, 0, 1920, 1040}, point{1520, 840}},
		{"minimized", rect{-32000, -32000, -31800, -31970}, rect{0, 0, 1920, 1040}, point{760, 420}},
	} {
		if got := dialogOrigin(tc.owner, tc.work, 400, 200); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A modeless instance uses the same template and WM_INITDIALOG as the modal
// path. Inspect it before showing any UI or blocking the test on user input.
func TestNativePrompt(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if unsafe.Sizeof(dialogTemplate{}) != 24 || unsafe.Sizeof(monitorInfo{}) != 40 {
		t.Fatal("Win32 dialog layout")
	}
	dir := t.TempDir()
	store, err := history.Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	a := newWindow(dir, config.Defaults(), store)
	if err = a.create(); err != nil {
		t.Fatal(err)
	}
	defer func() { destroyWindow.Call(a.hwnd); a.dropTheme(); active = nil }()
	create := user32.NewProc("CreateDialogIndirectParamW")
	getItem := user32.NewProc("GetDlgItem")
	work := monitorWorkArea(a.hwnd)
	for i, lang := range i18n.Languages {
		a.t = i18n.Load(lang)
		a.applyColors(i == 1)
		setWindowPos.Call(a.hwnd, 0, n(int(work.L)+24+40*i), n(int(work.T)+16+30*i), n(a.px(850)), n(a.px(680)), 0x14)
		owner := windowRect(a.hwnd)
		for _, action := range []string{"", "clear", "remove", "install"} {
			p := prompt{message: a.t["range_invalid"]}
			def := uintptr(1)
			if action != "" {
				p = prompt{a.t[action+"_confirm"], a.t[action]}
				def = 2
			}
			h, _, err := create.Call(a.instance, uintptr(unsafe.Pointer(&promptTemplate)), a.hwnd, dialogCallback, uintptr(unsafe.Pointer(&p)))
			if h == 0 {
				t.Fatal(err)
			}
			got := windowRect(h)
			want := dialogOrigin(owner, monitorWorkArea(a.hwnd), got.R-got.L, got.B-got.T)
			t.Logf("%s %s owner=%+v dialog=%+v", lang, action, owner, got)
			if got.L != want.X || got.T != want.Y || got.L >= got.R || got.T >= got.B {
				t.Errorf("dialog position %+v, expected origin %+v", got, want)
			}
			if parent, _, _ := user32.NewProc("GetWindow").Call(h, 4); parent != a.hwnd {
				t.Error("dialog lost its owner")
			}
			if send(h, 0x400, 0, 0)&0xffff != def {
				t.Error("unsafe default action")
			}
			body, _, _ := getItem.Call(h, 3)
			button, _, _ := getItem.Call(h, def)
			if p.message == "" || capture(body) != p.message || capture(button) == "" || send(body, 0x31, 0, 0) != a.fonts[bodyFont] || send(button, 0x31, 0, 0) != a.fonts[bodyFont] {
				t.Error("missing translation or inconsistent font")
			}
			if windowRect(body).B >= windowRect(button).T || windowRect(button).B >= got.B {
				t.Error("dialog fields do not fit")
			}
			destroyWindow.Call(h)
		}
	}
}
