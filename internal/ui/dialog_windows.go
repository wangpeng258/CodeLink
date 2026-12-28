package ui

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dialogBoxIndirect = user32.NewProc("DialogBoxIndirectParamW")
	endDialog         = user32.NewProc("EndDialog")
	getWindowRect     = user32.NewProc("GetWindowRect")
	monitorFromWindow = user32.NewProc("MonitorFromWindow")
	getMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	dialogCallback    = windows.NewCallback(dialogProc)
)

type monitorInfo struct {
	size         uint32
	screen, work rect
	flags        uint32
}

func monitorWorkArea(hwnd uintptr) rect {
	monitor, _, _ := monitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	var info monitorInfo
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
		return info.work
	}
	return workArea()
}

func windowRect(hwnd uintptr) rect {
	var r rect
	getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

// Coordinates are signed screen pixels, including for displays to the left
// of the primary one. Only move away from the owner centre to stay visible.
func dialogOrigin(owner, work rect, width, height int32) point {
	if owner.R <= owner.L || owner.B <= owner.T || owner.R <= work.L ||
		owner.L >= work.R || owner.B <= work.T || owner.T >= work.B {
		owner = work
	}
	x := owner.L + (owner.R-owner.L-width)/2
	y := owner.T + (owner.B-owner.T-height)/2
	return point{max(work.L, min(x, work.R-width)), max(work.T, min(y, work.B-height))}
}

// Standard DWORD-aligned DLGTEMPLATE followed by the three zero WORDs
// for menu, window class and title. Controls are sized in WM_INITDIALOG.
type dialogTemplate struct {
	style, extended     uint32
	count               uint16
	x, y, width, height int16
	menu, class, title  uint16
}

var promptTemplate = dialogTemplate{
	style: 0x80000000 | 0xc00000 | 0x80000 | 0x80, // popup, caption, system menu, modal frame
	width: 220, height: 85,
}

type prompt struct{ message, action string }

func (a *window) warn(key string) { a.showPrompt(prompt{message: a.t[key]}) }

func (a *window) ask(action string) bool {
	p := prompt{a.t[action+"_confirm"], a.t[action]}
	return p.message != "" && p.action != "" && a.showPrompt(p)
}

func (a *window) showPrompt(p prompt) bool {
	result, _, _ := dialogBoxIndirect.Call(a.instance, uintptr(unsafe.Pointer(&promptTemplate)), a.hwnd,
		dialogCallback, uintptr(unsafe.Pointer(&p)))
	if int32(result) == -1 || result == 0 {
		// If Windows cannot create the controls, never authorize an action.
		box(a.hwnd, p.message, 0x30)
	}
	return result == 1
}

func dialogProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	a := active
	if a == nil {
		return 0
	}
	switch msg {
	case 0x110: // WM_INITDIALOG, before the first visible frame
		if !a.initPrompt(h, *param[prompt](l)) {
			endDialog.Call(h, 0)
		}
		return 0 // initPrompt sets the initial keyboard focus
	case wmCommand:
		if w == 1 || w == 2 { // IDOK, IDCANCEL (including Esc)
			endDialog.Call(h, w)
			return 1
		}
	case wmClose:
		endDialog.Call(h, 2)
		return 1
	case wmCtlStatic, 0x136: // WM_CTLCOLORDLG
		setTextColor.Call(w, rgb(a.p.text))
		setBkColor.Call(w, rgb(a.p.surface))
		return a.brush(a.p.surface)
	}
	return 0
}

func (a *window) initPrompt(h uintptr, p prompt) bool {
	setText(h, "CodeLink")
	setCaptionTheme(h, a.dark)
	padding, width, buttonH := a.px(24), a.px(448), a.px(38)
	textW := width - 2*padding
	textArea := rect{R: int32(textW)}
	dc, _, _ := createCompatibleDC.Call(0)
	if dc == 0 {
		return false
	}
	old, _, _ := selectObject.Call(dc, a.fonts[bodyFont])
	// DT_CALCRECT | DT_WORDBREAK | DT_NOPREFIX
	drawText.Call(dc, uintptr(unsafe.Pointer(wide(p.message))), ^uintptr(0), uintptr(unsafe.Pointer(&textArea)), 0x400|0x10|0x800)
	selectObject.Call(dc, old)
	deleteDC.Call(dc)
	textH := max(a.px(28), int(textArea.B)+a.px(4))
	buttonY := padding + textH + padding
	var client rect
	getClientRect.Call(h, uintptr(unsafe.Pointer(&client)))
	frame := windowRect(h)
	w := int32(width) + frame.R - frame.L - client.R
	height := int32(buttonY+buttonH+padding) + frame.B - frame.T - client.B
	pos := dialogOrigin(windowRect(a.hwnd), monitorWorkArea(a.hwnd), w, height)
	if ok, _, _ := setWindowPos.Call(h, 0, uintptr(pos.X), uintptr(pos.Y), uintptr(w), uintptr(height), 0x14); ok == 0 {
		return false
	}

	add := func(class, caption string, id, style, x, y, width, height int) uintptr {
		child, _, _ := createWindowEx.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(caption))),
			n(wsChild|wsVisible|style), n(x), n(y), n(width), n(height), h, n(id), a.instance, 0)
		if child != 0 {
			if a.dark {
				applyControlTheme(child, true)
			}
			send(child, 0x30, a.fonts[bodyFont], 0)
		}
		return child
	}
	if add("STATIC", p.message, 3, 0x80, padding, padding, textW, textH) == 0 {
		return false
	}
	// Confirmation always starts on Cancel. A second Enter must never
	// approve clearing history, removing a subscription or restarting.
	id, label, right := 1, a.t["ok"], width-padding
	if p.action != "" {
		id, label = 2, a.t["cancel"]
		right -= a.px(196)
		if add("BUTTON", p.action, 1, wsTabStop, right+a.px(12), buttonY, a.px(184), buttonH) == 0 {
			return false
		}
	}
	def := add("BUTTON", label, id, wsTabStop|1, right-a.px(104), buttonY, a.px(104), buttonH)
	if def == 0 {
		return false
	}
	send(h, 0x401, n(id), 0) // DM_SETDEFID
	focus(def)
	return true
}
