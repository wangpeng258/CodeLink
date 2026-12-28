package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wangpeng258/CodeLink/internal/app"
	"github.com/wangpeng258/CodeLink/internal/config"
	"github.com/wangpeng258/CodeLink/internal/i18n"
	"github.com/wangpeng258/CodeLink/internal/ntfy"
)

const side = 178
const left = side + 30

var pages = []string{"home", "history", "sources", "rules", "options", "about"}
var glyphs = []string{"\ue80f", "\ue81c", "\ue701", "\ue71c", "\ue713", "\ue946"}

func (a *window) sidebar() {
	p := a.p
	a.panel(0, 0, side, a.height, p.side, p.side, 0)
	a.note(57, 18, 116, 39, "CodeLink", brandFont, p.text, dtLeft)
	for i, name := range pages {
		c := a.add(pageHome+i, nav, a.t[name], 12, 86+i*48, side-24, 42, 0)
		c.selected = a.page == pageHome+i
		c.icon = glyphs[i]
	}
	state, color := a.status()
	a.panel(24, a.height-70, 9, 9, color, color, 5)
	a.note(42, a.height-78, 132, 24, state, smallFont, p.text, dtLeft)
	a.note(24, a.height-49, 146, 24, "CodeLink  "+app.Version, smallFont, p.muted, dtLeft)
	a.note(left, 20, a.width-left-300, 44, a.t[pages[a.page-pageHome]], titleFont, p.text, dtLeft)
	if a.feedback != "" {
		start := left
		if a.page == pageSources && a.sourceIndex >= 0 {
			start += 116
		}
		a.note(start, a.height-60, min(268, a.width-start-332), 32, a.feedback, smallFont, a.feedbackColor, dtLeft)
	}
}
func (a *window) formButtons() {
	a.btn(idCancel, button, "cancel", a.width-258, a.height-64, 104)
	a.btn(idSave, primary, "save", a.width-142, a.height-64, 112)
}
func (a *window) home() {
	x, width, p := left, a.width-left-30, a.p
	pause := "pause"
	if a.paused {
		pause = "resume"
	}
	if a.cfg.Topic == "" {
		a.btn(pageSources+300, primary, "add", a.width-168, 24, 138)
	} else {
		a.btn(idPause, button, pause, a.width-278, 24, 114)
		a.btn(idReconnect, button, "reconnect", a.width-154, 24, 124)
	}
	a.panel(x, 84, width, 208, p.surface, p.line, 12)
	a.note(x+22, 101, width-44, 24, a.t["latest"], strongFont, p.muted, dtLeft)
	code, desc := "—  —  —  —", a.t["waiting"]
	if a.cfg.Topic == "" {
		desc = a.t["start_hint"]
	}
	if a.latest.Code != "" {
		code = a.latest.Code
		desc = a.sender(a.latest.Sender) + "    ·    " + a.latest.At.Format("15:04:05")
		if a.latest.Copied {
			desc += "    ·    " + a.t["copied"]
		}
	}
	a.note(x+20, 137, width-40, 69, code, codeFont, p.accent, dtCenter)
	a.note(x+22, 229, width-200, 38, desc, bodyFont, p.muted, dtLeft)
	a.btn(idCopy, primary, "copy", a.width-196, 229, 142)
	enableWindow.Call(a.hw(idCopy), flag(a.latest.Code != ""))
	a.note(x, 310, width-170, 38, a.t["recent"], strongFont, p.text, dtLeft)
	a.btn(pageHistory+300, button, "all", a.width-146, 310, 116)
	selected := a.reloadEntries("")
	if len(a.entries) > 4 {
		a.entries = a.entries[:4]
	}
	empty := "empty"
	if a.cfg.Limit == 0 {
		empty = "disabled"
	}
	a.table(x, 360, width, min(a.height-424, 160), a.historyRows(false), empty, selected)
}

// Keep the selected code stable when another message arrives above it.
func (a *window) reloadEntries(q string) int {
	id := ""
	if i := a.selection(); i >= 0 && i < len(a.entries) {
		id = a.entries[i].ID
	}
	a.entries = a.history.Search(q)
	for i, e := range a.entries {
		if e.ID == id {
			return i
		}
	}
	if a.page == pageHistory && len(a.entries) > 0 {
		return 0
	}
	return -1
}
func (a *window) sender(s string) string {
	if s == "" {
		return a.t["unknown"]
	}
	return s
}
func (a *window) historyRows(full bool) []row {
	var rows []row
	p := a.p
	for _, e := range a.entries {
		format := "15:04:05"
		if full {
			format = "2006-01-02  15:04:05"
		}
		rows = append(rows, row{{a.sender(e.Sender), 172, bodyFont, p.text, dtLeft}, {e.Code, 104, strongFont, p.accent, dtLeft}, {e.At.Format(format), 0, smallFont, p.muted, dtRight}})
	}
	return rows
}
func (a *window) historyPage() {
	w := a.width - left - 30
	a.edit(idSearch, "search", "", left, 80, w, 38, normal)
	selected := a.reloadEntries(a.value(idSearch))
	empty := "no_results"
	if a.cfg.Limit == 0 {
		empty = "disabled"
	} else if a.value(idSearch) == "" {
		empty = "empty"
	}
	a.table(left, 159, w, a.height-277, a.historyRows(true), empty, selected)
	a.note(left, a.height-110, w, 26, a.t["plain"], smallFont, a.p.muted, dtLeft)
	a.btn(idClear, danger, "clear", a.width-325, a.height-64, 134)
	a.btn(idCopyRow, primary, "copy_selected", a.width-179, a.height-64, 149)
	enableWindow.Call(a.hw(idCopyRow), flag(len(a.entries) > 0))
}
func (a *window) sourcesPage() {
	x, w := left, a.width-left-30
	a.btn(idAdd, button, "add", a.width-164, 24, 134)
	a.note(x, 76, w, 24, a.t["source_hint"], smallFont, a.p.muted, dtLeft)
	src := a.cfg.Sources()
	var rows []row
	for i, s := range src {
		state := a.stateAt(i)
		color := a.p.muted
		if state == ntfy.Connected {
			color = a.p.accent
		}
		topic := "••••"
		if len(s.Topic) > 6 {
			topic += s.Topic[len(s.Topic)-4:]
		}
		rows = append(rows, row{{fmt.Sprintf("%02d", i+1), 30, smallFont, a.p.muted, dtLeft}, {s.Host(), 192, strongFont, a.p.text, dtLeft}, {topic, 90, bodyFont, a.p.muted, dtLeft}, {a.t[state], 0, smallFont, color, dtRight}})
	}
	h := a.height - 440
	a.table(x, 112, w, h, rows, "no_sources", a.sourceIndex)
	s := config.Defaults().Source
	existing := a.sourceIndex >= 0 && a.sourceIndex < len(src)
	if existing {
		s = src[a.sourceIndex]
	}
	y := 112 + h + 13
	a.edit(idTopic, "topic", s.Topic, x, y, w, 38, normal)
	a.edit(idURL, "base", s.Base, x, y+74, w, 38, normal)
	label := "token"
	if s.Protected != "" {
		label = "keep"
		a.check(idForget, "forget", false, x+w-158, y+173, 158)
		w -= 174
	}
	a.edit(idToken, label, "", x, y+148, w, 38, password)
	if existing {
		a.btn(idRemove, danger, "remove", x, a.height-64, 104)
	}
	a.formButtons()
}
func (a *window) rulesPage() {
	r := a.cfg.Rules
	x, w := left, a.width-left-30
	a.edit(idAllow, "allow", r.Allow, x, 79, w, 38, normal)
	extra := (a.height - 570) / 2
	a.edit(idAliases, "aliases", r.Aliases, x, 154, w, 64+extra, multiline)
	a.edit(idExtract, "extract", r.Extract, x, 254+extra, w, 64+extra, multiline)
	a.note(x, 349+extra*2, w, 24, a.t["rule_hint"], smallFont, a.p.muted, dtLeft)
	a.edit(idRequire, "require", r.Require, x, 389+extra*2, (w-16)/2, 38, normal)
	a.edit(idExclude, "exclude", r.Exclude, x+(w+16)/2, 389+extra*2, (w-16)/2, 38, normal)
	a.formButtons()
}
func (a *window) optionsPage() {
	c := a.cfg
	x, w := left, a.width-left-30
	col := (w - 32) / 3
	for i, k := range []string{"heartbeat", "retry", "attempts", "limit", "dedupe", "autoclear"} {
		v := []int{c.Heartbeat, c.Retry, c.MaxRetries, c.Limit, c.DuplicateSeconds, c.ClearSeconds}[i]
		a.edit(idHeartbeat+i, k, strconv.Itoa(v), x+(col+16)*(i%3), 76+i/3*72, col, 37, numeric)
	}
	a.note(x, 214, w, 23, a.t["plain"], smallFont, a.p.muted, dtLeft)
	a.note(x, 236, w, 23, a.t["zeros"], smallFont, a.p.muted, dtLeft)
	for i, k := range []string{"startup", "autocopy", "dark", "hotkey", "long", "auto_update"} {
		v := []bool{c.AutoStart, c.AutoCopy, c.Dark, c.Hotkey, c.LongToast, c.CheckUpdates}[i]
		a.check(idStartup+i, k, v, x+i%2*(w/2+8), 269+i/2*41, w/2-8)
	}
	a.note(x, 401, w, 22, a.t["language"], smallFont, a.p.muted, dtLeft)
	for i, k := range i18n.Languages {
		a.add(idLang+i, choice, i18n.Names[i], x+i*(col+16), 430, col, 38, 0).selected = a.lang == k
	}
	a.formButtons()
}
func (a *window) aboutPage() {
	x, w := left, a.width-left-30
	p := a.p
	a.panel(x, 87, w, 156, p.surface, p.line, 12)
	a.note(x+24, 104, w-48, 42, "CodeLink   "+app.Version, titleFont, p.accent, dtLeft)
	a.note(x+24, 156, w-48, 30, a.t["tagline"], bodyFont, p.text, dtLeft)
	a.note(x+24, 192, w-48, 25, "MIT   /   github.com/wangpeng258/CodeLink", smallFont, p.muted, dtLeft)
	for i, k := range []string{"privacy", "plain", "tray_note", "update_note"} {
		a.note(x, 270+36*i, w, 28, a.t[k], smallFont, p.muted, dtLeft)
	}
	if a.updateText != "" {
		a.note(x, 424, w, 32, a.updateText, bodyFont, p.accent, dtLeft)
	}
	a.btn(idCheck, primary, "check", x, 480, 144)
	a.btn(idRelease, button, "releases", x+158, 480, 154)
	enableWindow.Call(a.hw(idCheck), flag(!a.checking))
}
func (a *window) status() (string, uintptr) {
	if a.cfg.Topic == "" {
		return a.t["unconfigured"], a.p.muted
	}
	if a.paused {
		return a.t["paused"], a.p.muted
	}
	count := 0
	state := ntfy.Connecting
	for i := range a.states {
		v := a.stateAt(i)
		if v == ntfy.Connected {
			count++
		} else if v == ntfy.Stopped || state != ntfy.Stopped {
			state = v
		}
	}
	if count > 0 {
		label := a.t["connected"]
		if len(a.states) > 1 {
			label += fmt.Sprintf(" %d/%d", count, len(a.states))
		}
		return label, a.p.accent
	}
	if state == ntfy.Stopped {
		return a.t[state], a.p.alert
	}
	return a.t[state], a.p.muted
}
func (a *window) stateAt(i int) string {
	if a.paused {
		return "paused"
	}
	if i < len(a.states) && strings.TrimSpace(a.states[i]) != "" {
		return a.states[i]
	}
	return ntfy.Connecting
}
