// Package notify implements the Windows Runtime toast ABI directly. Call from
// a locked OS thread initialized as a single-threaded apartment.
package notify

import (
	"fmt"
	"html"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	appID  = "Wangpeng258.CodeLink"
	scheme = "codelink-wp258"
)

var (
	com          = windows.NewLazySystemDLL("combase.dll")
	initialize   = com.NewProc("RoInitialize")
	uninitialize = com.NewProc("RoUninitialize")
	stringNew    = com.NewProc("WindowsCreateString")
	stringFree   = com.NewProc("WindowsDeleteString")
	activate     = com.NewProc("RoActivateInstance")
	factory      = com.NewProc("RoGetActivationFactory")
	setID        = windows.NewLazySystemDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID")
)

func failed(hr uintptr) bool { return int32(hr) < 0 }
func Initialize() bool       { hr, _, _ := initialize.Call(0); return !failed(hr) }
func Close()                 { uninitialize.Call() }

func setValue(path, key, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\`+path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(key, value)
}

// Protocol activation reopens the singleton, even from Action Center after
// exit. No URI, notification fields or network input enter the command line.
func Register() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	id, _ := windows.UTF16PtrFromString(appID)
	hr, _, _ := setID.Call(uintptr(unsafe.Pointer(id)))
	return !failed(hr) && setValue(`AppUserModelId\`+appID, "DisplayName", "CodeLink") == nil &&
		setValue(scheme, "", "URL:CodeLink") == nil && setValue(scheme, "URL Protocol", "") == nil &&
		setValue(scheme+`\shell\open\command`, "", `"`+exe+`" --show`) == nil
}

type hstring uintptr

func str(s string) hstring {
	buf, err := windows.UTF16FromString(s)
	if err != nil {
		return 0
	}
	var h hstring
	hr, _, _ := stringNew.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)-1), uintptr(unsafe.Pointer(&h)))
	if failed(hr) {
		return 0
	}
	return h
}
func (h hstring) free() {
	if h != 0 {
		stringFree.Call(uintptr(h))
	}
}

// IInspectable inherits three IUnknown and three IInspectable slots.
// The interfaces below use at most two additional methods each.
type object struct{ vtable *[8]uintptr }

func (o *object) release() { syscall.SyscallN(o.vtable[2], uintptr(unsafe.Pointer(o))) }
func (o *object) makeObject(slot int, arg unsafe.Pointer) *object {
	var result *object
	hr, _, _ := syscall.SyscallN(o.vtable[slot], uintptr(unsafe.Pointer(o)), uintptr(arg), uintptr(unsafe.Pointer(&result)))
	if failed(hr) {
		return nil
	}
	return result
}
func getFactory(class, iid string) *object {
	name := str(class)
	if name == 0 {
		return nil
	}
	defer name.free()
	guid, err := windows.GUIDFromString(iid)
	if err != nil {
		return nil
	}
	var f *object
	hr, _, _ := factory.Call(uintptr(name), uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&f)))
	if failed(hr) {
		return nil
	}
	return f
}
func markup(title, body string, long bool) string {
	duration := "short"
	if long {
		duration = "long"
	}
	return fmt.Sprintf(`<toast activationType="protocol" launch="%s:open" duration="%s"><visual><binding template="ToastGeneric"><text>%s</text><text>%s</text></binding></visual></toast>`, scheme, duration, html.EscapeString(title), html.EscapeString(body))
}
func create(xml string) *object {
	class := str("Windows.Data.Xml.Dom.XmlDocument")
	defer class.free()
	var instance *object
	hr, _, _ := activate.Call(uintptr(class), uintptr(unsafe.Pointer(&instance)))
	if failed(hr) || instance == nil {
		return nil
	}
	defer instance.release()
	docID, _ := windows.GUIDFromString("{f7f3a506-1e87-42d6-bcfb-b8c809fa5494}")
	doc := instance.makeObject(0, unsafe.Pointer(&docID))
	if doc == nil {
		return nil
	}
	defer doc.release()
	ioID, _ := windows.GUIDFromString("{6cd0e74e-ee65-4489-9ebf-ca43e87ba637}")
	loader := instance.makeObject(0, unsafe.Pointer(&ioID))
	if loader == nil {
		return nil
	}
	defer loader.release()
	x := str(xml)
	defer x.free()
	hr, _, _ = syscall.SyscallN(loader.vtable[6], uintptr(unsafe.Pointer(loader)), uintptr(x))
	if failed(hr) {
		return nil
	}
	f := getFactory("Windows.UI.Notifications.ToastNotification", "{04124b20-82c6-4229-b109-fd9ed4662b53}")
	if f == nil {
		return nil
	}
	defer f.release()
	return f.makeObject(6, unsafe.Pointer(doc))
}
func Show(title, body string, long bool) bool {
	toast := create(markup(title, body, long))
	if toast == nil {
		return false
	}
	defer toast.release()
	manager := getFactory("Windows.UI.Notifications.ToastNotificationManager", "{50ac103f-d235-4598-bbef-98fe4d1a3ad4}")
	if manager == nil {
		return false
	}
	defer manager.release()
	id := str(appID)
	defer id.free()
	var notifier *object
	hr, _, _ := syscall.SyscallN(manager.vtable[7], uintptr(unsafe.Pointer(manager)), uintptr(id), uintptr(unsafe.Pointer(&notifier)))
	if failed(hr) || notifier == nil {
		return false
	}
	defer notifier.release()
	hr, _, _ = syscall.SyscallN(notifier.vtable[6], uintptr(unsafe.Pointer(notifier)), uintptr(unsafe.Pointer(toast)))
	return !failed(hr)
}
