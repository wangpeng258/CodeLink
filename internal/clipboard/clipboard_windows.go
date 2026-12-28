package clipboard

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user      = windows.NewLazySystemDLL("user32.dll")
	kernel    = windows.NewLazySystemDLL("kernel32.dll")
	open      = user.NewProc("OpenClipboard")
	closeClip = user.NewProc("CloseClipboard")
	empty     = user.NewProc("EmptyClipboard")
	set       = user.NewProc("SetClipboardData")
	sequence  = user.NewProc("GetClipboardSequenceNumber")
	owner     = user.NewProc("GetClipboardOwner")
	alloc     = kernel.NewProc("GlobalAlloc")
	lock      = kernel.NewProc("GlobalLock")
	unlock    = kernel.NewProc("GlobalUnlock")
	free      = kernel.NewProc("GlobalFree")
	move      = kernel.NewProc("RtlMoveMemory")
)

func acquire(hwnd uintptr) bool {
	for i := 0; i < 5; i++ {
		if i > 0 {
			time.Sleep(time.Duration(i) * 8 * time.Millisecond)
		}
		if ok, _, _ := open.Call(hwnd); ok != 0 {
			return true
		}
	}
	return false
}

// Copy returns the clipboard generation assigned to the successful write.
func Copy(hwnd uintptr, code string) (uint32, bool) {
	data, err := windows.UTF16FromString(code)
	if err != nil {
		return 0, false
	}
	size := uintptr(len(data) * 2)
	mem, _, _ := alloc.Call(2, size) // GMEM_MOVEABLE
	if mem == 0 {
		return 0, false
	}
	defer func() {
		if mem != 0 {
			free.Call(mem)
		}
	}()
	p, _, _ := lock.Call(mem)
	if p == 0 {
		return 0, false
	}
	move.Call(p, uintptr(unsafe.Pointer(&data[0])), size)
	unlock.Call(mem)
	if !acquire(hwnd) {
		return 0, false
	}
	if ok, _, _ := empty.Call(); ok == 0 {
		closeClip.Call()
		return 0, false
	}
	if ok, _, _ := set.Call(13, mem); ok == 0 { // CF_UNICODETEXT
		closeClip.Call()
		return 0, false
	}
	mem = 0 // ownership transferred to Windows
	// Closing publishes synthesized formats and can advance the sequence.
	// Capture the committed generation, not the one observed during the write.
	if ok, _, _ := closeClip.Call(); ok == 0 {
		return 0, false
	}
	seq, _, _ := sequence.Call()
	return uint32(seq), true
}

// Only clear an unchanged clipboard still owned by this window. The check
// and clear run under the same OpenClipboard lock.
func Clear(hwnd uintptr, expected uint32) {
	if expected == 0 || !acquire(hwnd) {
		return
	}
	defer closeClip.Call()
	seq, _, _ := sequence.Call()
	w, _, _ := owner.Call()
	if uint32(seq) == expected && w == hwnd {
		empty.Call()
	}
}
