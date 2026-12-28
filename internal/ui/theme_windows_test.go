package ui

import (
	"runtime"
	"slices"
	"testing"
	"unsafe"

	"github.com/wangpeng258/CodeLink/internal/i18n"
)

func TestSwitchCoverage(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		a := window{dpi: dpi}
		w, h := a.px(36), a.px(20)
		style := switchStyle{w, h, 0, 0x404040, 0xffffff, false}
		off := style.raster()
		style.on = true
		on := style.raster()
		var trackEdge, thumbEdge bool
		for i, pixel := range off {
			x, y := i%w, i/w
			if pixel != off[(h-1-y)*w+x] || pixel != on[y*w+w-1-x] {
				t.Fatalf("asymmetric switch at %d dpi, (%d,%d)", dpi, x, y)
			}
			trackEdge = trackEdge || pixel > 0 && pixel < 0x404040
			thumbEdge = thumbEdge || pixel > 0x404040 && pixel < 0xffffff
		}
		if !trackEdge || !thumbEdge || off[0] != 0 || off[h/2*w+h/2] != 0xffffff || on[h/2*w+h/2] != 0x404040 {
			t.Fatalf("track or thumb lacks coverage at %d dpi", dpi)
		}
	}
}

// Normalize state colours, then compare the actual GDI text pixels. A change
// to font weight, baseline or horizontal placement fails even if the HWND
// itself did not move. Exclude the intentionally changing check mark and rail.
func TestStableSelectionText(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, dpi := range []int{96, 120, 144, 192} {
		a := &window{dpi: dpi}
		a.newTheme()
		defer a.dropTheme()
		w, h := a.px(146), a.px(42)
		dc, _, _ := createCompatibleDC.Call(0)
		header := [10]uint32{40, uint32(w), uint32(-h), 0x00200001}
		var pixels *uint32
		bmp, _, err := gdi32.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
		if bmp == 0 {
			t.Fatal(err)
		}
		old, _, _ := selectObject.Call(dc, bmp)
		area := rect{R: int32(w), B: int32(h)}
		check := func(kind int, caption string, left int) {
			t.Helper()
			const white = 0xffffff
			a.p = palette{bg: white, surface: white, side: white, line: white, tint: white, pressed: white}
			if kind == choice {
				a.p.accent = white
			}
			a.rows = []row{{{s: caption, font: bodyFont}}}
			c := control{kind: kind, caption: caption}
			draw := func(selected bool) []uint32 {
				c.selected = selected
				var state uint32
				if selected {
					state = 0x10
					if kind == list {
						state = 1
					}
				}
				a.paintItem(&c, area, dc, 0, state)
				gdi32.NewProc("GdiFlush").Call()
				data := unsafe.Slice(pixels, w*h)
				var result []uint32
				for y := a.px(6); y < h-a.px(6); y++ {
					result = append(result, data[y*w+a.px(left):(y+1)*w-a.px(8)]...)
				}
				return result
			}
			before, after := draw(false), draw(true)
			if !slices.ContainsFunc(before, func(color uint32) bool { return color&white != white }) || !slices.Equal(before, after) {
				t.Errorf("caption changed on selection: %q kind %d, %d dpi", caption, kind, dpi)
			}
		}
		for _, caption := range i18n.Names {
			check(choice, caption, 28)
		}
		check(choice, "自动", 28)
		check(nav, "偏好设置", 54)
		check(list, "测试账号", 16)
		selectObject.Call(dc, old)
		deleteObject.Call(bmp)
		deleteDC.Call(dc)
	}
}
