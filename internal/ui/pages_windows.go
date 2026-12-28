package ui

import (
	"fmt"
	"runtime"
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
	a.note(64, 18, 111, 39, "CodeLink", brandFont, p.text, dtLeft)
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
		y := a.height - 60
		if a.page == pageHome {
			y = a.height - 39
		}
		a.note(start, y, min(268, a.width-start-332), 32, a.feedback, smallFont, a.feedbackColor, dtLeft)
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
	const white = 0xffffff
	a.note(x+23, 94, width-46, 23, a.t["latest"], strongFont, white, dtLeft)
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
	a.note(x+20, 120, width-200, 67, code, codeFont, white, dtLeft)
	a.note(x+23, 191, width-46, 26, desc, bodyFont, white, dtLeft)
	a.add(idCopy, inverse, a.t["copy"], x+width-166, 133, 142, 44, 0)
	enableWindow.Call(a.hw(idCopy), flag(a.latest.Code != ""))
	a.note(x, 249, width-170, 38, a.t["recent"], strongFont, p.text, dtLeft)
	a.btn(pageHistory+300, button, "all", a.width-146, 249, 116)
	selected := a.reloadEntries("")
	if len(a.entries) > 3 {
		a.entries = a.entries[:3]
	}
	if selected < 0 || selected >= len(a.entries) {
		selected = 0
	}
	empty := "empty"
	if a.cfg.Limit == 0 {
		empty = "disabled"
	}
	a.table(x, 299, width, 121, a.historyRows(false), empty, selected)
	a.messageDetail(432, a.height-502, selected)
}

// The detail is a read-only native multiline edit, so long messages can be
// scrolled and the user can select text without triggering a clipboard write.
func (a *window) messageDetail(y, h, index int) {
	w := a.width - left - 30
	a.note(left, y, w, 23, a.t["original"], strongFont, a.p.text, dtLeft)
	a.add(idBody, field, a.originalText(index), left, y+29, w, max(56, h), readOnlyBody)
}
func (a *window) originalText(index int) string {
	text := a.t["empty"]
	if a.cfg.Limit == 0 {
		text = a.t["disabled"]
	} else if a.page == pageHistory && a.value(idSearch) != "" {
		text = a.t["no_results"]
	}
	if index >= 0 && index < len(a.entries) {
		text = a.entries[index].Body
		if text == "" {
			text = a.t["no_body"]
		}
	}
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"), "\n", "\r\n")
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
		code, color, font := e.Code, p.accent, strongFont
		if code == "" {
			code, color, font = a.t["no_code"], p.muted, smallFont
		}
		rows = append(rows, row{{a.sender(e.Sender), 164, bodyFont, p.text, dtLeft}, {code, 117, font, color, dtLeft}, {e.At.Format(format), 0, smallFont, p.muted, dtRight}})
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
	a.table(left, 159, w, a.height-411, a.historyRows(true), empty, selected)
	a.messageDetail(a.height-239, 90, selected)
	a.note(left, a.height-110, w, 26, a.t["plain"], smallFont, a.p.muted, dtLeft)
	a.btn(idClear, danger, "clear", a.width-325, a.height-64, 134)
	a.btn(idCopyRow, primary, "copy_selected", a.width-179, a.height-64, 149)
	enableWindow.Call(a.hw(idCopyRow), flag(selected >= 0 && selected < len(a.entries) && a.entries[selected].Code != ""))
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
	a.check(idAutoInstall, "auto_install", c.AutoInstall, x, 392, w)
	a.note(x, 437, w, 22, a.t["language"], smallFont, a.p.muted, dtLeft)
	for i, k := range i18n.Languages {
		a.add(idLang+i, choice, i18n.Names[i], x+i*(col+16), 463, col, 38, 0).selected = a.lang == k
	}
	a.formButtons()
}
func (a *window) aboutPage() {
	x, w := left, a.width-left-30
	p := a.p
	a.panel(x, 80, w, 118, p.surface, p.line, 14)
	a.note(x+118, 95, w-140, 36, "CodeLink   "+app.Version, titleFont, p.text, dtLeft)
	a.note(x+118, 130, w-137, 26, a.t["tagline"], bodyFont, p.muted, dtLeft)
	a.note(x+118, 158, w-137, 23, "MIT     /     Windows     /     "+runtime.GOARCH, smallFont, p.muted, dtLeft)
	a.note(x, 218, w, 26, a.t["updates"], strongFont, p.text, dtLeft)
	a.note(x, 247, w, 25, a.t["update_note"], smallFont, p.muted, dtLeft)
	u := a.updates
	status := a.t[u.key]
	if u.key == "" {
		status = a.t["check_hint"]
	}
	if u.release.Tag != "" {
		status += "   " + u.release.Tag
	}
	color := p.accent
	if strings.HasSuffix(u.key, "_error") {
		color = p.alert
	}
	a.note(x, 282, w, 28, status, bodyFont, color, dtLeft)
	a.btn(idCheck, primary, "check", x, 322, 138)
	a.btn(idInstall, button, "install", x+150, 322, 178)
	a.btn(idRelease, button, "releases", x+340, 322, 150)
	enableWindow.Call(a.hw(idCheck), flag(!u.busy && u.ready == nil))
	enableWindow.Call(a.hw(idInstall), flag(!u.busy && u.release.CanInstall()))
	a.note(x, 394, w, 28, a.t["feedback"], strongFont, p.text, dtLeft)
	a.note(x, 427, w, 26, a.t["project_note"], bodyFont, p.muted, dtLeft)
	a.add(idProject, choice, app.Project, x, 466, min(w, 410), 40, 0).selected = true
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
