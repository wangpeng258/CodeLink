package ui

import (
	"github.com/wangpeng258/CodeLink/internal/i18n"
	"github.com/wangpeng258/CodeLink/internal/storage"
	"golang.org/x/sys/windows"
	"unsafe"
)

type trayData struct {
	Size                uint32
	Wnd                 uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	BalloonIcon         uintptr
}

func put(dst []uint16, s string) { b, _ := windows.UTF16FromString(s); copy(dst[:len(dst)-1], b) }
func (a *window) trayInfo() trayData {
	d := trayData{Wnd: a.hwnd, ID: 1, Flags: 7, Callback: wmTray, Icon: a.smallIcon}
	d.Size = uint32(unsafe.Sizeof(d))
	put(d.Tip[:], "CodeLink")
	return d
}
func (a *window) installTray() {
	d := a.trayInfo()
	ok, _, _ := shell_NotifyIcon.Call(0, uintptr(unsafe.Pointer(&d)))
	a.tray = ok != 0
	if !a.tray {
		a.log.Record(storage.TrayFailed)
		a.show()
		a.warn("tray_error")
	}
}
func (a *window) removeTray() {
	d := a.trayInfo()
	shell_NotifyIcon.Call(2, uintptr(unsafe.Pointer(&d)))
	a.tray = false
}

// This is only a compatibility fallback for a failed WinRT operation.
func (a *window) balloon(title, body string) {
	d := a.trayInfo()
	d.Flags = 16
	d.InfoFlags = 1
	put(d.Title[:], title)
	put(d.Info[:], body)
	shell_NotifyIcon.Call(1, uintptr(unsafe.Pointer(&d)))
}
func (a *window) trayClick(l uintptr) {
	switch l {
	case 0x202, 0x203, 0x405:
		if !a.dirty {
			a.change(pageHome)
		}
		a.show()
	case 0x205, 0x7b:
		a.menu()
	}
}
func (a *window) drawMenu(d *drawItem) {
	id := int(d.Data)
	color, bg := a.p.text, a.p.surface
	if id == idStatus {
		_, color = a.status()
	} else if d.State&1 != 0 {
		bg = a.p.tint
		color = a.p.accent
	}
	a.fill(d.DC, d.Area, bg)
	r := d.Area
	r.L += int32(a.px(18))
	r.R -= int32(a.px(10))
	a.text(d.DC, r, a.menuText[id], bodyFont, color, dtLeft)
}
func (a *window) menu() {
	m, _, _ := createPopupMenu.Call()
	if m == 0 {
		return
	}
	defer destroyMenu.Call(m)
	a.menuText = map[int]string{}
	add := func(id int, s string) {
		a.menuText[id] = s
		flags := uintptr(0x100)
		if id == idStatus {
			flags |= 3
		}
		appendMenu.Call(m, flags, n(id), n(id))
	}
	divider := func() { appendMenu.Call(m, 0x800, 0, 0) }
	status, _ := a.status()
	add(idStatus, "CodeLink   ·   "+status)
	divider()
	add(idOpen, a.t["open"])
	add(pageOptions, a.t["options"])
	add(pageSources, a.t["sources"])
	add(pageHistory, a.t["history"])
	if a.paused {
		add(idPause, a.t["resume"])
	} else {
		add(idPause, a.t["pause"])
	}
	add(idReconnect, a.t["reconnect"])
	add(idCheck, a.t["check"])
	divider()
	for i, l := range i18n.Languages {
		name := i18n.Names[i]
		if l == a.cfg.Language {
			name += "   ✓"
		}
		add(idLang+i, name)
	}
	divider()
	add(idExit, a.t["exit"])
	var pt point
	getCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	setForegroundWindow.Call(a.hwnd)
	result, _, _ := trackPopupMenu.Call(m, 0x182, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	post(a.hwnd, 0)
	id := int(result)
	switch {
	case id == idExit:
		destroyWindow.Call(a.hwnd)
	case id == idOpen:
		a.change(pageHome)
		a.show()
	case id >= pageHome && id <= pageAbout:
		a.command(id, 0)
		a.show()
	case id == idPause || id == idReconnect:
		a.command(id, 0)
		a.autoRestart()
	case id == idCheck:
		a.change(pageAbout)
		a.show()
		a.checkUpdate(false)
	case id >= idLang && id < idLang+len(i18n.Languages):
		c := a.cfg
		c.Language = i18n.Languages[id-idLang]
		if a.commit(c) {
			a.change(a.page)
		}
	}
}
