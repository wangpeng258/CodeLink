// This client targets Windows amd64 and arm64. Both use 64-bit Win32 handles.
package ui

import (
	"golang.org/x/sys/windows"
	"strings"
	"unsafe"
)

var (
	user32                        = windows.NewLazySystemDLL("user32.dll")
	registerClassEx               = user32.NewProc("RegisterClassExW")
	createWindowEx                = user32.NewProc("CreateWindowExW")
	defWindowProc                 = user32.NewProc("DefWindowProcW")
	loadIcon                      = user32.NewProc("LoadIconW")
	loadCursor                    = user32.NewProc("LoadCursorW")
	getMessage                    = user32.NewProc("GetMessageW")
	translateMessage              = user32.NewProc("TranslateMessage")
	dispatchMessage               = user32.NewProc("DispatchMessageW")
	isDialogMessage               = user32.NewProc("IsDialogMessageW")
	postQuitMessage               = user32.NewProc("PostQuitMessage")
	postMessage                   = user32.NewProc("PostMessageW")
	sendMessage                   = user32.NewProc("SendMessageW")
	setWindowText                 = user32.NewProc("SetWindowTextW")
	getWindowText                 = user32.NewProc("GetWindowTextW")
	getWindowTextLength           = user32.NewProc("GetWindowTextLengthW")
	showWindow                    = user32.NewProc("ShowWindow")
	updateWindow                  = user32.NewProc("UpdateWindow")
	destroyWindow                 = user32.NewProc("DestroyWindow")
	setForegroundWindow           = user32.NewProc("SetForegroundWindow")
	findWindow                    = user32.NewProc("FindWindowW")
	setFocus                      = user32.NewProc("SetFocus")
	getFocus                      = user32.NewProc("GetFocus")
	getClientRect                 = user32.NewProc("GetClientRect")
	setWindowPos                  = user32.NewProc("SetWindowPos")
	moveWindow                    = user32.NewProc("MoveWindow")
	invalidateRect                = user32.NewProc("InvalidateRect")
	redrawWindow                  = user32.NewProc("RedrawWindow")
	beginPaint                    = user32.NewProc("BeginPaint")
	endPaint                      = user32.NewProc("EndPaint")
	drawText                      = user32.NewProc("DrawTextW")
	fillRect                      = user32.NewProc("FillRect")
	drawFocusRect                 = user32.NewProc("DrawFocusRect")
	getSystemMetrics              = user32.NewProc("GetSystemMetrics")
	getDpiForSystem               = user32.NewProc("GetDpiForSystem")
	setProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	messageBox                    = user32.NewProc("MessageBoxW")
	getCursorPos                  = user32.NewProc("GetCursorPos")
	createPopupMenu               = user32.NewProc("CreatePopupMenu")
	trackPopupMenu                = user32.NewProc("TrackPopupMenu")
	destroyMenu                   = user32.NewProc("DestroyMenu")
	appendMenu                    = user32.NewProc("AppendMenuW")
	registerWindowMessage         = user32.NewProc("RegisterWindowMessageW")
	registerHotKey                = user32.NewProc("RegisterHotKey")
	unregisterHotKey              = user32.NewProc("UnregisterHotKey")
	setTimer                      = user32.NewProc("SetTimer")
	killTimer                     = user32.NewProc("KillTimer")
	systemParametersInfo          = user32.NewProc("SystemParametersInfoW")
	drawIconEx                    = user32.NewProc("DrawIconEx")
	enableWindow                  = user32.NewProc("EnableWindow")
	getDlgCtrlID                  = user32.NewProc("GetDlgCtrlID")
	isIconic                      = user32.NewProc("IsIconic")
	isWindowVisible               = user32.NewProc("IsWindowVisible")
	kernel32                      = windows.NewLazySystemDLL("kernel32.dll")
	getModuleHandle               = kernel32.NewProc("GetModuleHandleW")
	gdi32                         = windows.NewLazySystemDLL("gdi32.dll")
	gradient                      = windows.NewLazySystemDLL("msimg32.dll").NewProc("GradientFill")
	roundRegion                   = gdi32.NewProc("CreateRoundRectRgn")
	selectRegion                  = gdi32.NewProc("SelectClipRgn")
	saveDC                        = gdi32.NewProc("SaveDC")
	restoreDC                     = gdi32.NewProc("RestoreDC")
	loadImage                     = user32.NewProc("LoadImageW")
	createFont                    = gdi32.NewProc("CreateFontW")
	createSolidBrush              = gdi32.NewProc("CreateSolidBrush")
	deleteObject                  = gdi32.NewProc("DeleteObject")
	setBkMode                     = gdi32.NewProc("SetBkMode")
	setTextColor                  = gdi32.NewProc("SetTextColor")
	setBkColor                    = gdi32.NewProc("SetBkColor")
	createCompatibleDC            = gdi32.NewProc("CreateCompatibleDC")
	createCompatibleBitmap        = gdi32.NewProc("CreateCompatibleBitmap")
	selectObject                  = gdi32.NewProc("SelectObject")
	deleteDC                      = gdi32.NewProc("DeleteDC")
	bitBlt                        = gdi32.NewProc("BitBlt")
	roundRect                     = gdi32.NewProc("RoundRect")
	createPen                     = gdi32.NewProc("CreatePen")
	dwmapi                        = windows.NewLazySystemDLL("dwmapi.dll")
	dwmSetWindowAttribute         = dwmapi.NewProc("DwmSetWindowAttribute")
	uxtheme                       = windows.NewLazySystemDLL("uxtheme.dll")
	setWindowTheme                = uxtheme.NewProc("SetWindowTheme")
	shell32                       = windows.NewLazySystemDLL("shell32.dll")
	shell_NotifyIcon              = shell32.NewProc("Shell_NotifyIconW")
	shellExecute                  = shell32.NewProc("ShellExecuteW")
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type message struct {
	Wnd     uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type windowClass struct {
	Size, Style                   uint32
	Proc                          uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
	SmallIcon                     uintptr
}
type paint struct {
	DC                 uintptr
	Erase              int32
	Rect               rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type drawItem struct {
	Kind, ID, Index, Action, State uint32
	Wnd, DC                        uintptr
	Area                           rect
	Data                           uintptr
}
type measureItem struct {
	Kind, ID, Index, Width, Height uint32
	Data                           uintptr
}
type minMax struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack point }

const (
	wmDestroy          = 2
	wmSize             = 5
	wmPaint            = 15
	wmClose            = 16
	wmErase            = 20
	wmMinMax           = 36
	wmDrawItem         = 43
	wmMeasureItem      = 44
	wmCommand          = 273
	wmTimer            = 275
	wmCtlEdit          = 307
	wmCtlList          = 308
	wmCtlStatic        = 312
	wmHotkey           = 0x312
	wmDpiChanged       = 0x2e0
	wmTray             = 0x8001
	wmEvent            = 0x8002
	wmReveal           = 0x8003
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x10000
	wsVScroll          = 0x200000
	wsClipChildren     = 0x02000000
	wsOverlappedWindow = 0xcf0000
	ownerDraw          = 0xB
	dtLeft             = 0
	dtCenter           = 1
	dtRight            = 2
	emSetLimitText     = 0xC5
	lbSetSel           = 0x186
	lbGetSel           = 0x188
)

func wide(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func n(i int) uintptr { return uintptr(i) }
func flag(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}
func post(hwnd uintptr, id uint32) { postMessage.Call(hwnd, uintptr(id), 0, 0) }
func send(hwnd uintptr, id, w, l uintptr) uintptr {
	r, _, _ := sendMessage.Call(hwnd, id, w, l)
	return r
}
func capture(hwnd uintptr) string {
	count, _, _ := getWindowTextLength.Call(hwnd)
	buf := make([]uint16, count+1)
	getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), count+1)
	return windows.UTF16ToString(buf)
}
func setText(hwnd uintptr, text string) {
	setWindowText.Call(hwnd, uintptr(unsafe.Pointer(wide(text))))
}
func invalid(hwnd uintptr) { invalidateRect.Call(hwnd, 0, 0) }

// Windows owns the lifetime of structures passed via LPARAM. Interpret the
// pointer only in the corresponding synchronous window procedure call.
func param[T any](l uintptr) *T { return *(**T)(unsafe.Pointer(&l)) }
func box(hwnd uintptr, body string, style uintptr) uintptr {
	r, _, _ := messageBox.Call(hwnd, uintptr(unsafe.Pointer(wide(body))), uintptr(unsafe.Pointer(wide("CodeLink"))), style)
	return r
}
func focus(hwnd uintptr) {
	if hwnd != 0 {
		setFocus.Call(hwnd)
	}
}
func workArea() rect {
	var area rect
	if ok, _, _ := systemParametersInfo.Call(48, 0, uintptr(unsafe.Pointer(&area)), 0); ok != 0 {
		return area
	}
	w, _, _ := getSystemMetrics.Call(0)
	h, _, _ := getSystemMetrics.Call(1)
	return rect{0, 0, int32(w), int32(h)}
}
