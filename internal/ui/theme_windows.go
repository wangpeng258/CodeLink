package ui

import (
	"unsafe"

	"github.com/wangpeng258/CodeLink/internal/config"
	"golang.org/x/sys/windows/registry"
)

type palette struct{ bg, side, surface, text, muted, line, accent, onAccent, tint, alert, pressed, online, subtle, inactive uintptr }

func rgb(v uintptr) uintptr { return (v&255)<<16 | v&0xff00 | v>>16 }
func colors(dark bool) palette {
	if dark {
		return palette{
			bg: 0x101a2b, side: 0x132137, surface: 0x1b2b42, text: 0xf4f8ff,
			muted: 0xb4c5de, line: 0x3e5574, accent: 0x8ac7ff, onAccent: 0x082348,
			tint: 0x203f68, alert: 0xffaaa5, pressed: 0x6db3f6, online: 0x58dfb4,
			subtle: 0x263951, inactive: 0x617994,
		}
	}
	return palette{
		bg: 0xf5f8fd, side: 0xffffff, surface: 0xffffff, text: 0x122641,
		muted: 0x506581, line: 0xd6e1f0, accent: 0x065bcd, onAccent: 0xffffff,
		tint: 0xe3efff, alert: 0xb63640, pressed: 0x0047aa, online: 0x09765d,
		subtle: 0xebf1f9, inactive: 0x788ba5,
	}
}

var themes = []string{config.ThemeAuto, config.ThemeLight, config.ThemeDark}

func systemDark() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	return err == nil && v == 0
}

func wantsDark(theme string) bool {
	return theme == config.ThemeDark || theme == config.ThemeAuto && systemDark()
}

func applyControlTheme(hwnd uintptr, dark bool) {
	if dark {
		setWindowTheme.Call(hwnd, uintptr(unsafe.Pointer(wide("DarkMode_Explorer"))), 0)
		return
	}
	setWindowTheme.Call(hwnd, 0, 0)
}

// Keep the child windows alive across system changes. This preserves the
// current input, insertion point and selection, including unsaved settings.
func (a *window) refreshTheme() {
	dark := wantsDark(a.theme)
	if a.dark == dark {
		return
	}
	a.applyColors(dark)
	for _, c := range a.controls {
		applyControlTheme(c.hwnd, dark)
	}
	a.layout()
}

func (a *window) applyColors(useDark bool) {
	a.dark = useDark
	clear(a.switches)
	a.p = colors(useDark)
	setCaptionTheme(a.hwnd, useDark)
}

func setCaptionTheme(hwnd uintptr, useDark bool) {
	dark := uint32(flag(useDark))
	if hr, _, _ := dwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4); int32(hr) < 0 {
		dwmSetWindowAttribute.Call(hwnd, 19, uintptr(unsafe.Pointer(&dark)), 4)
	}
}

const (
	bodyFont = iota
	strongFont
	titleFont
	codeFont
	smallFont
	brandFont
	iconFont
	fontCount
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
	a.applyColors(wantsDark(a.theme))
	// Keep Chinese text on one face, including mixed-language choices and SMS.
	const name = "Microsoft YaHei UI"
	specs := []fontSpec{
		{name, 16, 400}, {name, 16, 600}, {name, 27, 600}, {"Consolas", 56, 700},
		{name, 14, 400}, {"Segoe UI", 23, 700}, {"Segoe MDL2 Assets", 18, 400},
	}
	for i, s := range specs {
		a.fonts[i], _, _ = createFont.Call(n(-a.px(s.size)), 0, 0, 0, n(s.weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(s.face))))
	}
	a.brushes = map[uintptr]uintptr{}
	a.pens = map[uintptr]uintptr{}
	a.switches = make(map[switchStyle][]uint32)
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
	bufferedPaint(dest, client, a.drawSurface)
}

// Render one complete frame for both the page and owner-drawn controls.
// Client and list item coordinates may have different origins.
func bufferedPaint(dest uintptr, area rect, render func(uintptr, rect)) {
	w, h := area.R-area.L, area.B-area.T
	if w <= 0 || h <= 0 {
		return
	}
	dc, _, _ := createCompatibleDC.Call(dest)
	if dc != 0 {
		defer deleteDC.Call(dc)
		bmp, _, _ := createCompatibleBitmap.Call(dest, uintptr(w), uintptr(h))
		if bmp != 0 {
			defer deleteObject.Call(bmp)
			old, _, _ := selectObject.Call(dc, bmp)
			if old != 0 {
				defer selectObject.Call(dc, old)
				render(dc, rect{R: w, B: h})
				bitBlt.Call(dest, uintptr(area.L), uintptr(area.T), uintptr(w), uintptr(h), dc, 0, 0, 0x00cc0020)
				return
			}
		}
	}
	// If the back buffer could not be allocated, still draw the control.
	saved, _, _ := saveDC.Call(dest)
	render(dest, area)
	restoreDC.Call(dest, saved)
}
func (a *window) drawSurface(dc uintptr, client rect) {
	a.fill(dc, client, a.p.bg)
	for _, b := range a.blocks {
		a.rounded(dc, b.area, b.fill, b.border, b.radius)
	}
	if a.page == pageHome {
		a.banner(dc, a.area(left, 84, a.width-left-margin, 156))
	}
	if a.icon != 0 {
		drawIconEx.Call(dc, n(a.px(18)), n(a.px(22)), a.icon, n(a.px(44)), n(a.px(44)), 0, 0, 3)
		if a.page == pageAbout {
			drawIconEx.Call(dc, n(a.px(left+18)), n(a.px(102)), a.brandIcon, n(a.px(82)), n(a.px(82)), 0, 0, 3)
		}
	}
	for _, l := range a.labels {
		a.text(dc, l.area, l.text, l.font, l.color, l.align)
	}
	cur, _, _ := getFocus.Call()
	for _, c := range a.controls {
		if c.kind == field || c.kind == list {
			line := a.p.line
			r := c.area
			if c.hwnd == cur {
				line = a.p.accent
				a.rounded(dc, r, line, line, 10)
				r = inset(r, int32(a.px(1)))
			}
			a.rounded(dc, r, a.p.surface, line, 9)
		}
	}
}

// Match the cyan-to-blue direction of the supplied mark. Win32's TRIVERTEX
// carries 16-bit color channels and one consecutive pair forms a gradient.
type vertex struct {
	x, y           int32
	r, g, b, alpha uint16
}

func (a *window) banner(dc uintptr, r rect) {
	colors := [2]vertex{{r.L, r.T, 0x0700, 0x6800, 0xd800, 0}, {r.R, r.B, 0, 0x4900, 0xc900, 0}}
	if a.dark {
		colors[0].g = 0x5800
		colors[0].b = 0xbc00
		colors[1].g = 0x3400
		colors[1].b = 0x9100
	}
	corners := n(a.px(36))
	region, _, _ := roundRegion.Call(uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), corners, corners)
	saved, _, _ := saveDC.Call(dc)
	if r.L >= 0 {
		selectRegion.Call(dc, region)
	}
	pair := [2]uint32{0, 1}
	gradient.Call(dc, uintptr(unsafe.Pointer(&colors[0])), 2, uintptr(unsafe.Pointer(&pair)), 1, 0)
	restoreDC.Call(dc, saved)
	deleteObject.Call(region)
}
func inset(r rect, size int32) rect {
	return rect{r.L + size, r.T + size, r.R - size, r.B - size}
}

func (a *window) rail(dc uintptr, r rect, offset int) {
	x := r.L + int32(a.px(offset))
	y := (r.T+r.B)/2 - int32(a.px(11))
	a.rounded(dc, rect{x, y, x + int32(a.px(4)), y + int32(a.px(22))}, a.p.accent, a.p.accent, 2)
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
	bufferedPaint(d.DC, d.Area, func(dc uintptr, area rect) {
		a.paintItem(c, area, dc, d.Index, d.State)
	})
}

func (a *window) paintItem(c *control, area rect, dc uintptr, index, state uint32) {
	r, p := area, a.p
	px := func(i int) int32 { return int32(a.px(i)) }
	pressed, disabled := state&1 != 0, state&4 != 0
	focused := state&0x10 != 0 && state&0x200 == 0
	if c.kind == list {
		a.fill(dc, r, p.surface)
		if int(index) >= len(a.rows) {
			return
		}
		if pressed {
			a.rounded(dc, inset(r, px(2)), p.tint, p.tint, 7)
			a.rail(dc, r, 6)
		}
		x := r.L + px(16)
		for i, part := range a.rows[index] {
			edge := x + px(part.width)
			if part.width <= 0 {
				edge = r.R - px(16)
			}
			fg := part.color
			if pressed && i == 0 && part.align != dtCenter {
				fg = p.accent
			}
			a.text(dc, rect{x, r.T, edge, r.B}, part.s, part.font, fg, part.align)
			x = edge + px(12)
		}
		return
	}

	bg, line, fg, font := p.surface, p.line, p.text, bodyFont
	a.fill(dc, r, p.bg)
	switch c.kind {
	case nav:
		a.fill(dc, r, p.side)
		bg, line = p.side, p.side
		if c.selected {
			bg, line, fg = p.tint, p.tint, p.accent
		}
	case primary:
		bg, line, fg, font = p.accent, p.accent, p.onAccent, strongFont
	case inverse:
		offX, offY := c.area.L-px(left), c.area.T-px(84)
		a.banner(dc, rect{-offX, -offY, px(a.width-left-margin) - offX, px(156) - offY})
		bg, line, fg, font = 0xffffff, 0xffffff, 0x0049ba, strongFont
	case danger:
		fg = p.alert
	case toggle:
		bg, line = p.bg, p.bg
	case choice:
		if c.selected {
			bg, line, fg = p.accent, p.accent, p.onAccent
		}
	}
	switch {
	case disabled:
		fg, bg, line = p.muted, p.subtle, p.subtle
	case pressed:
		bg, line, fg = p.tint, p.accent, p.accent
		if c.kind == primary || c.kind == choice && c.selected {
			bg, line, fg = p.pressed, p.pressed, p.onAccent
		}
	case state&0x40 != 0 && !c.selected && c.kind != primary:
		bg, line = p.tint, p.tint
	}
	if focused {
		ring := p.accent
		if c.kind == inverse {
			ring = 0xffffff
		}
		a.rounded(dc, r, ring, ring, 10)
		r = inset(r, px(2))
		line = p.surface
	}
	a.rounded(dc, r, bg, line, 9)
	r = area
	align := uintptr(dtCenter)
	switch c.kind {
	case nav:
		if c.selected {
			a.rail(dc, r, 5)
		}
		icon := r
		icon.L += px(18)
		icon.R = icon.L + px(22)
		a.text(dc, icon, c.icon, iconFont, fg, dtCenter)
		r.L = icon.R + px(14)
		r.R -= px(6)
		align = dtLeft
	case toggle:
		a.drawSwitch(dc, r, bg, c.selected)
		r.L += px(52)
		align = dtLeft
	case choice:
		if c.selected {
			check := r
			check.L += px(8)
			check.R = check.L + px(20)
			a.text(dc, check, "\ue73e", iconFont, fg, dtCenter)
		}
		// Leave identical space on both sides in every state, including focus.
		r.L += px(28)
		r.R -= px(28)
	}
	a.text(dc, r, c.caption, font, fg, align)
}
