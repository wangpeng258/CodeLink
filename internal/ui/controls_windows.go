package ui

import (
	"slices"
	"strings"
	"unsafe"
)

const (
	nav = iota
	button
	primary
	inverse
	danger
	choice
	toggle
	field
	list
)
const (
	pageHome = iota + 100
	pageHistory
	pageSources
	pageRules
	pageOptions
	pageAbout
)
const (
	idList = iota + 200
	idReconnect
	idPause
	idCopy
	idCopyRow
	idClear
	idSearch
	idAdd
	idRemove
	idTopic
	idTitle
	idURL
	idToken
	idForget
	idTrial
	idAllow
	idAliases
	idExtract
	idRequire
	idExclude
	idHeartbeat
	idRetry
	idAttempts
	idLimit
	idDedupe
	idAutoClear
	idStartup
	idAutoCopy
	idLong
	idUpdateAuto
	idCheck
	idRelease
	idSave
	idCancel
	idExit
	idOpen
	idStatus
	idBody
	idProject
	idInstall
	idAutoInstall
	idLang  = 300
	idTheme = 310
)
const (
	normal       = 0x80
	numeric      = 0x2080
	password     = 0xA0
	multiline    = 0x1044 | wsVScroll
	readOnlyBody = 0x844 | wsVScroll
)

type control struct {
	hwnd, font    uintptr
	bounds        rect
	area          rect
	kind          int
	caption, icon string
	selected      bool
}
type cell struct {
	s            string
	width, font  int
	color, align uintptr
}
type row []cell

func (a *window) add(id, kind int, caption string, x, y, w, h, style int) *control {
	isNew := a.controls[id] == nil
	if isNew {
		class := "BUTTON"
		flags := uintptr(wsChild | wsVisible | wsTabStop)
		switch kind {
		case field:
			class = "EDIT"
			flags |= n(style)
		case list:
			class = "LISTBOX"
			flags |= wsVScroll | 1 | 0x10 | 0x40 | 0x100
		default:
			flags |= ownerDraw | 0x4000
		}
		hwnd, _, _ := createWindowEx.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(caption))), flags, 0, 0, 0, 0, a.hwnd, n(id), a.instance, 0)
		c := &control{hwnd: hwnd, kind: kind, caption: caption}
		a.controls[id] = c
		if a.dark {
			applyControlTheme(hwnd, true)
		}
		if kind == field {
			if style == readOnlyBody {
				send(hwnd, emSetLimitText, 256<<10, 0)
			} else {
				send(hwnd, emSetLimitText, 8192, 0)
			}
		}
	}
	c := a.controls[id]
	if (kind != field || style == readOnlyBody) && c.caption != caption {
		c.caption = caption
		setText(c.hwnd, caption)
	}
	c.kind = kind
	if c.font != a.fonts[bodyFont] {
		c.font = a.fonts[bodyFont]
		send(c.hwnd, 0x30, c.font, 0)
		if kind == list {
			send(c.hwnd, 0x1a0, 0, n(a.px(rowHeight)))
		}
	}
	c.area = a.area(x, y, w, h)
	if kind == field {
		x += 10
		y += 9
		w -= 20
		h -= 16
	}
	if kind == list {
		x += 2
		y += 2
		w -= 4
		h -= 4
	}
	bounds := a.area(x, y, w, h)
	if c.bounds != bounds {
		c.bounds = bounds
		moveWindow.Call(c.hwnd, uintptr(bounds.L), uintptr(bounds.T), uintptr(bounds.R-bounds.L), uintptr(bounds.B-bounds.T), 0)
	}
	return c
}
func (a *window) btn(id, kind int, key string, x, y, w int) *control {
	return a.add(id, kind, a.t[key], x, y, w, 40, 0)
}
func (a *window) edit(id int, key, val string, x, y, w, h, style int) {
	a.note(x, y, w, 21, a.t[key], smallFont, a.p.text, dtLeft)
	if style == multiline {
		val = strings.ReplaceAll(strings.ReplaceAll(val, "\r\n", "\n"), "\n", "\r\n")
	}
	a.add(id, field, val, x, y+27, w, h, style)
}
func (a *window) check(id int, key string, selected bool, x, y, w int) {
	fresh := a.controls[id] == nil
	c := a.btn(id, toggle, key, x, y, w)
	if fresh {
		c.selected = selected
	}
}
func (a *window) hw(id int) uintptr {
	if c := a.controls[id]; c != nil {
		return c.hwnd
	}
	return 0
}
func (a *window) value(id int) string {
	return strings.TrimSpace(strings.ReplaceAll(capture(a.hw(id)), "\r\n", "\n"))
}
func (a *window) checked(id int) bool { return a.controls[id] != nil && a.controls[id].selected }
func (a *window) note(x, y, w, h int, s string, font int, color, align uintptr) {
	a.labels = append(a.labels, label{a.area(x, y, w, h), s, font, color, align})
}
func (a *window) panel(x, y, w, h int, fill, border uintptr, r int) {
	a.blocks = append(a.blocks, block{a.area(x, y, w, h), fill, border, r})
}
func (a *window) selection() int {
	if a.hw(idList) == 0 {
		return -1
	}
	return int(int32(send(a.hw(idList), lbGetSel, 0, 0)))
}
func (a *window) table(x, y, w, h int, rows []row, empty string, selected int) {
	fresh := a.hw(idList) == 0
	c := a.add(idList, list, "", x, y, w, h, 0)
	placeholder := len(rows) == 0
	if placeholder {
		rows = []row{{{a.t[empty], 0, bodyFont, a.p.muted, dtCenter}}}
	}
	hwnd := c.hwnd
	if !fresh && slices.EqualFunc(a.rows, rows, slices.Equal[row]) {
		if placeholder {
			selected = -1
		}
		if a.selection() != selected {
			send(hwnd, lbSetSel, n(selected), 0)
		}
		return
	}
	a.rows = rows
	top := send(hwnd, 0x18e, 0, 0)
	send(hwnd, 0xb, 0, 0)
	send(hwnd, 0x184, 0, 0)
	for _, r := range rows {
		var fields []string
		for _, p := range r {
			fields = append(fields, p.s)
		}
		str := wide(strings.Join(fields, "   "))
		sendMessage.Call(hwnd, 0x180, 0, uintptr(unsafe.Pointer(str)))
	}
	if !placeholder && selected >= 0 && selected < len(rows) {
		send(hwnd, lbSetSel, n(selected), 0)
	}
	// A fresh list must scroll to the selected subscription. On a timer
	// refresh preserve the user's current scroll position instead.
	if !fresh && top < uintptr(len(rows)) {
		send(hwnd, 0x197, top, 0)
	}
	send(hwnd, 0xb, 1, 0)
	invalid(hwnd)
}
func (a *window) change(page int) {
	a.layoutBusy = true
	if a.controls == nil {
		a.controls = make(map[int]*control)
	}
	// Keep the sidebar and the subscription list in place. Switching a
	// subscription only needs to replace its editor, not reset the scroll.
	keepList := page == pageSources && a.page == pageSources && a.selection() == a.sourceIndex
	for id, c := range a.controls {
		if c.kind == nav || keepList && c.kind == list {
			continue
		}
		destroyWindow.Call(c.hwnd)
		delete(a.controls, id)
	}
	a.entries = nil
	if !keepList {
		a.rows = nil
	}
	a.page = page
	a.dirty = false
	a.lang = a.cfg.Language
	a.theme = a.cfg.Theme
	a.refreshTheme()
	a.layoutBusy = false
	a.layout()
	switch page {
	case pageSources:
		focus(a.hw(idTitle))
	case pageHistory:
		focus(a.hw(idSearch))
	case pageRules:
		focus(a.hw(idTrial))
	case pageOptions:
		for i, theme := range themes {
			if theme == a.theme {
				focus(a.hw(idTheme + i))
				break
			}
		}
	default:
		focus(a.hw(page))
	}
}
func (a *window) layout() {
	if a.layoutBusy || a.width == 0 || a.page == 0 {
		return
	}
	a.layoutBusy = true
	defer func() { a.layoutBusy = false }()
	a.labels = nil
	a.blocks = nil
	a.sidebar()
	switch a.page {
	case pageHome:
		a.home()
	case pageHistory:
		a.historyPage()
	case pageSources:
		a.sourcesPage()
	case pageOptions:
		a.optionsPage()
	case pageRules:
		a.rulesPage()
	case pageAbout:
		a.aboutPage()
	}
	redrawWindow.Call(a.hwnd, 0, 0, 0x81)
}
