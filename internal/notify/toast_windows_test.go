package notify

import (
	"runtime"
	"testing"
)

func TestCreateToastWithoutPublishing(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !Initialize() {
		t.Skip("no Windows Runtime apartment")
	}
	defer Close()
	for _, long := range []bool{false, true} {
		o := create(markup("CodeLink <&>", "示例\nTest", long))
		if o == nil {
			t.Fatal("WinRT ToastNotification construction failed")
		}
		o.release()
	}
}
