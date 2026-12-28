package ui

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"github.com/wangpeng258/CodeLink/internal/app"
	"github.com/wangpeng258/CodeLink/internal/config"
	"github.com/wangpeng258/CodeLink/internal/history"
	"github.com/wangpeng258/CodeLink/internal/i18n"
	"github.com/wangpeng258/CodeLink/internal/startup"
	"github.com/wangpeng258/CodeLink/internal/storage"
	"github.com/wangpeng258/CodeLink/internal/verification"
)

func (a *window) feedbackFor(key string, bad bool) {
	a.feedback = a.t[key]
	a.feedbackColor = a.p.accent
	if bad {
		a.feedbackColor = a.p.alert
	}
	setTimer.Call(a.hwnd, timerFeedback, 3000, 0)
	a.layout()
}

// Changing a choice never moves its caption, its neighbours or the caret
// in a partially edited field. A palette change still repaints the window.
func (a *window) selectChoice(first, count, id int) {
	for i := first; i < first+count; i++ {
		if c := a.controls[i]; c != nil && c.selected != (i == id) {
			c.selected = i == id
			invalid(c.hwnd)
		}
	}
}

func (a *window) command(id, code int) {
	if a.layoutBusy {
		return
	}
	if id == idSearch && code == 0x300 {
		send(a.hw(idList), lbSetSel, ^uintptr(0), 0)
		send(a.hw(idList), 0x197, 0, 0)
		a.layout()
		return
	}
	if code == 0x300 && id != idBody {
		if id != idTrial {
			a.dirty = true
		}
		if a.page == pageRules {
			a.layout()
		}
		return
	}
	if id == idList {
		idx := a.selection()
		if idx < 0 {
			return
		}
		if a.page == pageSources && code == 1 && idx != a.sourceIndex && idx < len(a.cfg.Sources()) {
			a.sourceIndex = idx
			a.feedback = ""
			a.change(pageSources)
		} else if code == 1 && a.page != pageSources && idx < len(a.entries) {
			c := a.controls[idBody]
			if c != nil {
				c.caption = a.originalText(idx)
				setText(c.hwnd, c.caption)
			}
			if a.page == pageHistory {
				enableWindow.Call(a.hw(idCopyRow), flag(a.entries[idx].Code != ""))
			}
		} else if code == 2 && a.page != pageSources {
			a.copyRow()
		}
		return
	}
	if code == 0x100 || code == 0x200 {
		invalid(a.hwnd)
		return
	}
	if code != 0 {
		return
	}
	if id >= pageHome && id <= pageAbout {
		if id == a.page {
			return
		}
		a.feedback = ""
		if id == pageSources && a.sourceIndex < 0 && a.cfg.Topic != "" {
			a.sourceIndex = 0
		}
		a.change(id)
		return
	}
	if a.feedback != "" {
		a.feedback = ""
		a.layout()
	}
	if c := a.controls[id]; c != nil && c.kind == toggle {
		a.dirty = true
		c.selected = !c.selected
		if id == idUpdateAuto && !c.selected {
			a.controls[idAutoInstall].selected = false
			invalid(a.hw(idAutoInstall))
		}
		if id == idAutoInstall && c.selected {
			a.controls[idUpdateAuto].selected = true
			invalid(a.hw(idUpdateAuto))
		}
		invalid(c.hwnd)
		return
	}
	if id >= idTheme && id < idTheme+len(themes) {
		if a.theme != themes[id-idTheme] {
			a.dirty = true
			a.theme = themes[id-idTheme]
			a.selectChoice(idTheme, len(themes), id)
			a.refreshTheme()
		}
		return
	}
	if id >= idLang && id < idLang+len(i18n.Languages) {
		if a.lang != i18n.Languages[id-idLang] {
			a.dirty = true
			a.lang = i18n.Languages[id-idLang]
			a.selectChoice(idLang, len(i18n.Languages), id)
		}
		return
	}
	switch id {
	case pageSources + 300, idAdd:
		a.sourceIndex = -1
		a.change(pageSources)
	case pageHistory + 300:
		a.change(pageHistory)
	case idCopy:
		a.copyEntry(a.latest)
	case idCopyRow:
		a.copyRow()
	case idClear:
		if a.ask("clear") {
			if err := a.history.Clear(); err != nil {
				a.warn("storage_error")
				return
			}
			a.latest = history.Entry{}
			a.layout()
		}
	case idPause:
		a.paused = !a.paused
		a.restart()
	case idReconnect:
		a.paused = false
		a.restart()
	case idRemove:
		sources := a.cfg.Sources()
		if i := a.sourceIndex; i >= 0 && i < len(sources) && a.ask("remove") {
			c := a.cfg
			c.SetSources(slices.Delete(sources, i, i+1))
			if a.commit(c) {
				a.sourceIndex = min(i, len(c.Sources())-1)
				a.change(pageSources)
			}
		}
	case idCancel:
		if a.cfg.Topic == "" && a.page == pageSources {
			a.hide()
		} else {
			a.change(pageHome)
		}
	case idSave:
		a.save()
	case idCheck:
		a.checkUpdate(false)
	case idInstall:
		if a.updates.key == "downloading" {
			a.cancelDownload()
			return
		}
		if !a.updates.busy && a.updates.release.CanInstall() && a.ask("install") {
			if a.updates.ready != nil {
				a.installUpdate(true)
			} else {
				a.downloadUpdate(true)
			}
		}
	case idRelease, idProject:
		url := app.Project
		if id == idRelease {
			url = app.Releases
		}
		if r, _, _ := shellExecute.Call(a.hwnd, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(url))), 0, 0, 1); r <= 32 {
			a.warn("link_error")
		}
	}
}
func (a *window) rulesFromForm() verification.Rules {
	return verification.Rules{Allow: a.value(idAllow), Aliases: a.value(idAliases), Extract: a.value(idExtract), Require: a.value(idRequire), Exclude: a.value(idExclude)}
}
func (a *window) save() {
	c := a.cfg
	index := a.sourceIndex
	switch a.page {
	case pageSources:
		src := c.Sources()
		s := config.Source{Title: a.value(idTitle), Topic: a.value(idTopic), Base: strings.TrimRight(a.value(idURL), "/")}
		token := a.value(idToken)
		if index >= 0 && index < len(src) && !a.checked(idForget) && token == "" {
			old := src[index]
			if old.Base != s.Base && old.Protected != "" {
				a.warn("token_host")
				return
			}
			s.Protected = old.Protected
		} else if token != "" && !a.checked(idForget) {
			var err error
			s.Protected, err = config.Protect(token)
			if err != nil {
				a.warn("token_invalid")
				return
			}
		}
		if err := s.Validate(); err != nil {
			a.warn(err.Error())
			return
		}
		if index < 0 || index >= len(src) {
			index = len(src)
			src = append(src, s)
		} else {
			src[index] = s
		}
		c.SetSources(src)
	case pageOptions:
		dest := []*int{&c.Heartbeat, &c.Retry, &c.MaxRetries, &c.Limit, &c.DuplicateSeconds, &c.ClearSeconds}
		for i, v := range dest {
			n, err := strconv.Atoi(a.value(idHeartbeat + i))
			if err != nil {
				a.warn("range_invalid")
				return
			}
			*v = n
		}
		c.AutoStart = a.checked(idStartup)
		c.AutoCopy = a.checked(idAutoCopy)
		c.Theme = a.theme
		c.LongToast = a.checked(idLong)
		c.CheckUpdates = a.checked(idUpdateAuto)
		c.AutoInstall = a.checked(idAutoInstall)
		c.Language = a.lang
	case pageRules:
		c.Rules = a.rulesFromForm()
	default:
		return
	}
	first := a.cfg.Topic == "" && c.Topic != ""
	if a.commit(c) {
		a.sourceIndex = index
		page := a.page
		if first {
			page = pageHome
		}
		a.change(page)
		a.feedbackFor("saved", false)
	}
}
func (a *window) commit(c config.Config) bool {
	if err := c.Validate(); err != nil {
		a.warn(err.Error())
		return false
	}
	old := a.cfg
	if c.AutoStart != old.AutoStart {
		if err := startup.Set(c.AutoStart); err != nil {
			a.warn("startup_error")
			return false
		}
	}
	if err := c.Save(a.dir); err != nil {
		if c.AutoStart != old.AutoStart {
			_ = startup.Set(old.AutoStart)
		}
		a.log.Record(storage.SaveFailed)
		a.warn("storage_error")
		return false
	}
	if c.ClearSeconds != old.ClearSeconds {
		killTimer.Call(a.hwnd, timerClear)
		a.clipSeq = 0
	}
	if c.Limit != old.Limit {
		if err := a.history.Resize(c.Limit); err != nil {
			a.log.Record(storage.SaveFailed)
			a.warn("storage_error")
		}
		if c.Limit == 0 {
			a.latest = history.Entry{}
			a.entries = nil
		}
	}
	a.cfg = c
	a.receiver.Parser, _ = c.Rules.Compile()
	if c.Language != old.Language {
		a.t = i18n.Load(c.Language)
	}
	if !config.SameConnections(c.Sources(), old.Sources()) || c.Heartbeat != old.Heartbeat || c.Retry != old.Retry || c.MaxRetries != old.MaxRetries {
		a.paused = false
		a.restart()
	}
	if c.CheckUpdates != old.CheckUpdates || c.AutoInstall != old.AutoInstall {
		a.scheduleUpdates()
	}
	return true
}
