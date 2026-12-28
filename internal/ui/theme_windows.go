package ui

import (
	"strings"
	"unsafe"
)

type palette struct{ bg, side, surface, text, muted, line, accent, onAccent, tint, alert, pressed uintptr }

func rgb(v uintptr) uintptr { return (v&255)<<16 | v&0xff00 | v>>16 }
func colors(dark bool) palette {
	if dark {
		return palette{0x171d23, 0x11171c, 0x202930, 0xf1f6f7, 0xaebec5, 0x425159, 0x67ded1, 0x093630, 0x173e3a, 0xff9b94, 0x329f90}
	}
	return palette{0xf5f8fa, 0xebf1f3, 0xffffff, 0x142832, 0x485f6b, 0xc4d2d8, 0x006d64, 0xffffff, 0xd5f0ec, 0xb42c2c, 0x005349}
}

const (
	bodyFont = iota
	strongFont
	titleFont
	codeFont
	smallFont
	brandFont
	iconFont
	checkFont
)

type fontSpec struct {
	face         string
	size, weight int
}
type label struct {
	area         rect
	text         string
	font         int
	color, align uintptr
}
type block struct {
	area         rect
	fill, border uintptr
	radius       int
}

func (a *window) px(i int) int { return (i*a.dpi + 48) / 96 }
func (a *window) area(x, y, w, h int) rect {
	return rect{int32(a.px(x)), int32(a.px(y)), int32(a.px(x + w)), int32(a.px(y + h))}
}
func (a *window) newTheme() {
	a.p = colors(a.cfg.Dark)
	name := "Segoe UI"
	if strings.HasPrefix(a.cfg.Language, "zh-") {
		name = "Microsoft YaHei UI"
		if a.cfg.Language == "zh-TW" {
			name = "Microsoft JhengHei UI"
		}
	}
	specs := []fontSpec{{name, 15, 400}, {name, 15, 600}, {name, 25, 600}, {"Consolas", 54, 700}, {name, 13, 400}, {"Segoe UI", 21, 700}, {"Segoe MDL2 Assets", 17, 400}, {"Segoe UI", 17, 700}}
	for i, s := range specs {
		a.fonts[i], _, _ = createFont.Call(n(-a.px(s.size)), 0, 0, 0, n(s.weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(s.face))))
	}
	a.brushes = map[uintptr]uintptr{}
	a.pens = map[uintptr]uintptr{}
	dark := uint32(flag(a.cfg.Dark))
	if hr, _, _ := dwmSetWindowAttribute.Call(a.hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4); int32(hr) < 0 {
		dwmSetWindowAttribute.Call(a.hwnd, 19, uintptr(unsafe.Pointer(&dark)), 4)
	}
}
func (a *window) dropTheme() {
	for _, obj := range a.fonts {
		deleteObject.Call(obj)
	}
	for _, obj := range a.brushes {
		deleteObject.Call(obj)
	}
	for _, obj := range a.pens {
		deleteObject.Call(obj)
	}
}
func (a *window) brush(c uintptr) uintptr {
	if b := a.brushes[c]; b != 0 {
		return b
	}
	b, _, _ := createSolidBrush.Call(rgb(c))
	a.brushes[c] = b
	return b
}
func (a *window) pen(c uintptr) uintptr {
	if p := a.pens[c]; p != 0 {
		return p
	}
	p, _, _ := createPen.Call(0, 1, rgb(c))
	a.pens[c] = p
	return p
}
func (a *window) fill(dc uintptr, r rect, c uintptr) {
	fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), a.brush(c))
}
func (a *window) rounded(dc uintptr, r rect, fill, line uintptr, rad int) {
	b, _, _ := selectObject.Call(dc, a.brush(fill))
	p, _, _ := selectObject.Call(dc, a.pen(line))
	d := n(a.px(2 * rad))
	roundRect.Call(dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), d, d)
	selectObject.Call(dc, p)
	selectObject.Call(dc, b)
}
func (a *window) text(dc uintptr, r rect, s string, font int, c, align uintptr) {
	if s == "" {
		return
	}
	old, _, _ := selectObject.Call(dc, a.fonts[font])
	setBkMode.Call(dc, 1)
	setTextColor.Call(dc, rgb(c))
	drawText.Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), align|4|32|0x800|0x8000)
	selectObject.Call(dc, old)
}
func (a *window) paint() {
	var ps paint
	dest, _, _ := beginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer endPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	if dest == 0 || a.width == 0 {
		return
	}
	var client rect
	getClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&client)))
	dc, _, _ := createCompatibleDC.Call(dest)
	bmp, _, _ := createCompatibleBitmap.Call(dest, uintptr(client.R), uintptr(client.B))
	old, _, _ := selectObject.Call(dc, bmp)
	a.drawSurface(dc, client)
	bitBlt.Call(dest, 0, 0, uintptr(client.R), uintptr(client.B), dc, 0, 0, 0x00cc0020)
	selectObject.Call(dc, old)
	deleteObject.Call(bmp)
	deleteDC.Call(dc)
}
func (a *window) drawSurface(dc uintptr, client rect) {
	a.fill(dc, client, a.p.bg)
	for _, b := range a.blocks {
		a.rounded(dc, b.area, b.fill, b.border, b.radius)
	}
	if a.icon != 0 {
		drawIconEx.Call(dc, n(a.px(18)), n(a.px(23)), a.icon, n(a.px(30)), n(a.px(30)), 0, 0, 3)
	}
	for _, l := range a.labels {
		a.text(dc, l.area, l.text, l.font, l.color, l.align)
	}
	cur, _, _ := getFocus.Call()
	for _, c := range a.controls {
		if c.kind == field || c.kind == list {
			line := a.p.line
			if c.hwnd == cur {
				line = a.p.accent
			}
			a.rounded(dc, c.area, a.p.surface, line, 7)
		}
	}
}
func (a *window) drawItem(d *drawItem) {
	if d.Kind == 1 {
		a.drawMenu(d)
		return
	}
	c := a.controls[int(d.ID)]
	if c == nil {
		return
	}
	r, dc := d.Area, d.DC
	pad := int32(a.px(12))
	if c.kind == list {
		bg := a.p.surface
		if d.State&1 != 0 {
			bg = a.p.tint
		}
		a.fill(dc, r, bg)
		if int(d.Index) < len(a.rows) {
			row := a.rows[d.Index]
			x := r.L + pad
			for _, part := range row {
				edge := x + int32(a.px(part.width))
				if part.width <= 0 {
					edge = r.R - pad
				}
				a.text(dc, rect{x, r.T, edge, r.B}, part.s, part.font, part.color, part.align)
				x = edge + pad
			}
		}
	} else {
		bg, line, fg, font := a.p.surface, a.p.line, a.p.text, bodyFont
		a.fill(dc, r, a.p.bg)
		switch c.kind {
		case nav:
			a.fill(dc, r, a.p.side)
			bg = a.p.side
			line = bg
			if c.selected {
				bg = a.p.tint
				line = bg
				fg = a.p.accent
				font = strongFont
			}
		case primary:
			bg = a.p.accent
			line = bg
			fg = a.p.onAccent
			font = strongFont
		case danger:
			fg = a.p.alert
		case toggle:
			bg = a.p.bg
			line = bg
		case choice:
			if c.selected {
				bg = a.p.tint
				line = a.p.accent
				fg = a.p.accent
			}
		}
		if d.State&4 != 0 {
			fg = a.p.muted
			bg = a.p.side
			line = bg
		}
		if d.State&1 != 0 {
			bg = a.p.tint
			line = a.p.accent
			fg = a.p.accent
			if c.kind == primary {
				bg = a.p.pressed
				line = bg
				fg = a.p.onAccent
			}
		}
		if d.State&0x10 != 0 {
			line = a.p.accent
		}
		a.rounded(dc, r, bg, line, 7)
		align := uintptr(dtCenter)
		if c.kind == nav {
			icon := r
			icon.L += pad
			icon.R = icon.L + int32(a.px(22))
			a.text(dc, icon, c.icon, iconFont, fg, dtCenter)
			r.L = icon.R + pad
			r.R -= pad / 2
			align = dtLeft
		} else if c.kind == toggle {
			size := int32(a.px(18))
			check := rect{r.L + 4, (r.B - size) / 2, r.L + 4 + size, (r.B + size) / 2}
			if c.selected {
				a.rounded(dc, check, a.p.accent, a.p.accent, 4)
				a.text(dc, check, "\ue73e", iconFont, a.p.onAccent, dtCenter)
			} else {
				a.rounded(dc, check, a.p.surface, a.p.muted, 4)
			}
			r.L = check.R + pad
			align = dtLeft
		}
		a.text(dc, r, c.caption, font, fg, align)
	}
	if d.State&0x10 != 0 {
		f := d.Area
		f.L += 3
		f.T += 3
		f.R -= 3
		f.B -= 3
		drawFocusRect.Call(dc, uintptr(unsafe.Pointer(&f)))
	}
}
