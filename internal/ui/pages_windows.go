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

const (
	side      = 196
	margin    = 32
	left      = side + margin
	rowHeight = 44
)

var pages = []string{"home", "history", "sources", "rules", "options", "about"}
var glyphs = []string{"\ue80f", "\ue81c", "\ue701", "\ue71c", "\ue713", "\ue946"}

func (a *window) sidebar() {
	p := a.p
	a.panel(0, 0, side, a.height, p.side, p.side, 0)
	a.panel(side-1, 0, 1, a.height, p.line, p.line, 0)
	a.note(72, 22, 118, 44, "CodeLink", brandFont, p.text, dtLeft)
	for i, name := range pages {
		c := a.add(pageHome+i, nav, a.t[name], 12, 94+i*52, side-24, 44, 0)
		c.selected = a.page == pageHome+i
		c.icon = glyphs[i]
	}
	state, color := a.status()
	a.panel(22, a.height-102, side-44, 1, p.line, p.line, 0)
	a.panel(25, a.height-73, 10, 10, color, color, 5)
	a.note(45, a.height-81, side-51, 26, state, smallFont, p.text, dtLeft)
	a.note(25, a.height-51, side-30, 24, "CodeLink   v"+app.Version, smallFont, p.muted, dtLeft)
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
	a.btn(idCancel, button, "cancel", a.width-260, a.height-68, 104)
	a.btn(idSave, primary, "save", a.width-144, a.height-68, 112)
}
func (a *window) home() {
	x, width, p := left, a.width-left-margin, a.p
	pause := "pause"
	if a.paused {
		pause = "resume"
	}
	if a.cfg.Topic == "" {
		a.btn(pageSources+300, primary, "add", a.width-170, 24, 138)
	} else {
		a.btn(idPause, button, pause, a.width-282, 24, 114)
		a.btn(idReconnect, button, "reconnect", a.width-156, 24, 124)
	}
	const white = 0xffffff
	a.note(x+26, 101, width-52, 24, a.t["latest"], strongFont, white, dtLeft)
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
	a.note(x+23, 124, width-197, 67, code, codeFont, white, dtLeft)
	a.note(x+26, 196, width-52, 26, desc, bodyFont, white, dtLeft)
	a.add(idCopy, inverse, a.t["copy"], x+width-178, 139, 152, 46, 0)
	enableWindow.Call(a.hw(idCopy), flag(a.latest.Code != ""))
	a.note(x, 258, width-170, 40, a.t["recent"], strongFont, p.text, dtLeft)
	a.btn(pageHistory+300, button, "all", a.width-148, 258, 116)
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
	a.table(x, 310, width, rowHeight*3+4, a.historyRows(false), empty, selected)
	a.messageDetail(464, a.height-540, selected)
}

// The detail is a read-only native multiline edit, so long messages can be
// scrolled and the user can select text without triggering a clipboard write.
func (a *window) messageDetail(y, h, index int) {
	w := a.width - left - margin
	a.note(left, y, w, 23, a.t["original"], strongFont, a.p.text, dtLeft)
	a.add(idBody, field, a.originalText(index), left, y+32, w, max(56, h), readOnlyBody)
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
		rows = append(rows, row{{a.sender(e.Sender), (a.width - left - margin) / 3, bodyFont, p.text, dtLeft}, {code, 128, font, color, dtLeft}, {e.At.Format(format), 0, smallFont, p.muted, dtRight}})
	}
	return rows
}
func (a *window) historyPage() {
	w := a.width - left - margin
	a.edit(idSearch, "search", "", left, 82, w, 40, normal)
	selected := a.reloadEntries(a.value(idSearch))
	empty := "no_results"
	if a.cfg.Limit == 0 {
		empty = "disabled"
	} else if a.value(idSearch) == "" {
		empty = "empty"
	}
	a.table(left, 165, w, a.height-429, a.historyRows(true), empty, selected)
	a.messageDetail(a.height-248, 92, selected)
	a.note(left, a.height-110, w, 26, a.t["plain"], smallFont, a.p.muted, dtLeft)
	a.btn(idClear, danger, "clear", a.width-327, a.height-68, 134)
	a.btn(idCopyRow, primary, "copy_selected", a.width-181, a.height-68, 149)
	enableWindow.Call(a.hw(idCopyRow), flag(selected >= 0 && selected < len(a.entries) && a.entries[selected].Code != ""))
}
func (a *window) sourcesPage() {
	x, w, p := left, a.width-left-margin, a.p
	a.btn(idAdd, primary, "add", a.width-172, 24, 140)
	a.note(x, 76, w, 24, a.t["source_hint"], smallFont, p.muted, dtLeft)
	src := a.cfg.Sources()
	nameW := w - 418
	for i, label := range []string{"subscription", "topic_column", "connection", "last_heartbeat"} {
		offsets := []int{0, nameW + 12, nameW + 116, nameW + 240}
		widths := []int{nameW, 92, 112, 156}
		a.note(x+18+offsets[i], 114, widths[i], 22, a.t[label], smallFont, p.muted, dtLeft)
	}
	var rows []row
	for i, s := range src {
		state := a.stateAt(i)
		color := p.muted
		if state == ntfy.Connected {
			color = p.online
		} else if state == ntfy.Stopped {
			color = p.alert
		}
		topic := "••••"
		if len(s.Topic) > 6 {
			topic += s.Topic[len(s.Topic)-4:]
		}
		beat := "—"
		if at := a.heartbeats[s.Endpoint()]; !at.IsZero() {
			beat = at.Local().Format("01-02  15:04:05")
		} else if state == ntfy.Connected {
			beat = a.t["waiting_heartbeat"]
		}
		rows = append(rows, row{{s.Name(), nameW, strongFont, p.text, dtLeft}, {topic, 92, smallFont, p.muted, dtLeft}, {a.t[state], 112, smallFont, color, dtLeft}, {beat, 0, smallFont, p.text, dtLeft}})
	}
	y := a.height - 324
	a.table(x, 144, w, y-164, rows, "no_sources", a.sourceIndex)
	s := config.Defaults().Source
	existing := a.sourceIndex >= 0 && a.sourceIndex < len(src)
	if existing {
		s = src[a.sourceIndex]
	}
	half := (w - 16) / 2
	a.edit(idTitle, "title", s.Title, x, y, half, 40, normal)
	a.edit(idTopic, "topic", s.Topic, x+half+16, y, w-half-16, 40, normal)
	a.edit(idURL, "base", s.Base, x, y+80, w, 40, normal)
	label := "token"
	if s.Protected != "" {
		label = "keep"
		a.check(idForget, "forget", false, x+w-172, y+187, 172)
		w -= 184
	}
	a.edit(idToken, label, "", x, y+160, w, 40, password)
	if existing {
		a.btn(idRemove, danger, "remove", x, a.height-68, 104)
	}
	a.formButtons()
}

func (a *window) rulePreview() (string, uintptr) {
	sample := a.value(idTrial)
	if sample == "" {
		return a.t["trial_empty"], a.p.muted
	}
	parser, err := a.rulesFromForm().Compile()
	if err != nil {
		return a.t["trial_error"], a.p.alert
	}
	result, ok := parser.Message(sample)
	if !ok {
		return a.t["trial_filtered"], a.p.alert
	}
	if result.Code == "" {
		return a.t["no_code"], a.p.muted
	}
	return result.Code, a.p.accent
}

func (a *window) rulesPage() {
	r := a.cfg.Rules
	x, w, p := left, a.width-left-margin, a.p
	a.note(x, 72, w, 24, a.t["rules_intro"], smallFont, p.muted, dtLeft)
	more := max(0, (a.height-625)/2)
	// Re-evaluate the unsaved form against the local sample only. This
	// bypasses real deliveries, deduplication, alerts and the clipboard.
	a.note(x, 107, w-148, 22, a.t["trial"], smallFont, p.text, dtLeft)
	a.note(x+w-134, 107, 134, 22, a.t["trial_result"], smallFont, p.text, dtCenter)
	a.add(idTrial, field, a.t["sample"], x, 134, w-148, 40, normal)
	row := func(id int, key, val string, y, h, style int) {
		a.edit(id, key, val, x, y, w, h, style)
		a.note(x+132, y, w-132, 21, a.t[key+"_hint"], smallFont, p.muted, dtLeft)
	}
	row(idAllow, "allow", r.Allow, 188, 40, normal)
	row(idAliases, "aliases", r.Aliases, 268, 54+more, multiline)
	row(idExtract, "extract", r.Extract, 362+more, 54+more, multiline)
	y := 456 + 2*more
	half := (w - 16) / 2
	a.edit(idRequire, "require", r.Require, x, y, half, 40, normal)
	a.edit(idExclude, "exclude", r.Exclude, x+half+16, y, w-half-16, 40, normal)
	a.note(x, y+73, w, 22, a.t["filter_hint"], smallFont, p.muted, dtLeft)
	text, fg := a.rulePreview()
	a.panel(x+w-134, 134, 134, 40, p.tint, p.tint, 9)
	a.note(x+w-134, 134, 134, 40, text, strongFont, fg, dtCenter)
	a.formButtons()
}

func (a *window) optionsPage() {
	c := a.cfg
	x, w, p := left, a.width-left-margin, a.p
	gap := min(18, max(0, (a.height-625)/5))
	group := func(id, y int, key, selected string, values, names []string) {
		a.note(x, y, 104, 42, a.t[key], strongFont, p.text, dtLeft)
		col := (w - 110 - 16) / 3
		for i, value := range values {
			a.add(id+i, choice, names[i], x+110+i*(col+8), y, col, 42, 0).selected = selected == value
		}
	}
	group(idTheme, 82, "theme", a.theme, themes, []string{a.t["auto"], a.t["light"], a.t["dark"]})
	group(idLang, 136+gap, "language", a.lang, i18n.Languages, i18n.Names)
	a.panel(x, 194+gap, w, 1, p.line, p.line, 0)
	col := (w - 32) / 3
	for i, k := range []string{"heartbeat", "retry", "attempts", "limit", "dedupe", "autoclear"} {
		v := []int{c.Heartbeat, c.Retry, c.MaxRetries, c.Limit, c.DuplicateSeconds, c.ClearSeconds}[i]
		a.edit(idHeartbeat+i, k, strconv.Itoa(v), x+(col+16)*(i%3), 206+gap+i/3*(76+gap), col, 40, numeric)
	}
	y := 356 + 2*gap
	a.note(x, y, w, 22, a.t["plain"], smallFont, p.muted, dtLeft)
	a.note(x, y+23, w, 22, a.t["zeros"], smallFont, p.muted, dtLeft)
	a.panel(x, y+54+gap, w, 1, p.line, p.line, 0)
	y += 61 + gap
	for i, k := range []string{"startup", "autocopy", "long", "auto_update"} {
		v := []bool{c.AutoStart, c.AutoCopy, c.LongToast, c.CheckUpdates}[i]
		a.check(idStartup+i, k, v, x+i%2*(w/2+8), y+i/2*(44+gap), w/2-8)
	}
	a.check(idAutoInstall, "auto_install", c.AutoInstall, x, y+2*(44+gap), w)
	a.formButtons()
}

func (a *window) aboutPage() {
	x, w := left, a.width-left-margin
	p := a.p
	a.panel(x, 84, w, 120, p.surface, p.line, 14)
	a.note(x+118, 99, w-140, 36, "CodeLink   "+app.Version, titleFont, p.text, dtLeft)
	a.note(x+118, 134, w-137, 26, a.t["tagline"], bodyFont, p.muted, dtLeft)
	a.note(x+118, 162, w-137, 23, "MIT     /     Windows     /     "+runtime.GOARCH, smallFont, p.muted, dtLeft)
	a.note(x, 232, w, 26, a.t["updates"], strongFont, p.text, dtLeft)
	a.note(x, 264, w, 25, a.t["update_note"], smallFont, p.muted, dtLeft)
	u := a.updates
	status := a.updateStatus()
	color := p.accent
	if strings.HasSuffix(u.key, "_error") {
		color = p.alert
	}
	a.note(x, 306, w, 28, status, bodyFont, color, dtLeft)
	a.btn(idCheck, primary, "check", x, 350, 138)
	install := "install"
	if u.key == "downloading" {
		install = "cancel_download"
	} else if u.release.CanInstall() && strings.HasSuffix(u.key, "_error") && u.key != "install_error" {
		install = "retry_download"
	}
	a.btn(idInstall, button, install, x+150, 350, 178)
	a.btn(idRelease, button, "releases", x+340, 350, 150)
	enableWindow.Call(a.hw(idCheck), flag(!u.busy && u.ready == nil))
	enableWindow.Call(a.hw(idInstall), flag(u.key == "downloading" || !u.busy && u.release.CanInstall()))
	a.panel(x, 420, w, 1, p.line, p.line, 0)
	a.note(x, 446, w, 28, a.t["feedback"], strongFont, p.text, dtLeft)
	a.note(x, 478, w, 26, a.t["project_note"], bodyFont, p.muted, dtLeft)
	a.add(idProject, button, app.Project, x, 524, min(w, 424), 44, 0)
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
		return label, a.p.online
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
