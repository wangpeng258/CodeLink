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

func (a *window) warn(key string)     { box(a.hwnd, a.t[key], 0x30) }
func (a *window) ask(key string) bool { return box(a.hwnd, a.t[key], 0x134) == 6 }
func (a *window) feedbackFor(key string, bad bool) {
	a.feedback = a.t[key]
	a.feedbackColor = a.p.accent
	if bad {
		a.feedbackColor = a.p.alert
	}
	setTimer.Call(a.hwnd, timerFeedback, 3000, 0)
	a.layout()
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
	if id == idList {
		idx := a.selection()
		if idx < 0 {
			return
		}
		if a.page == pageSources && code == 1 && idx < len(a.cfg.Sources()) {
			a.sourceIndex = idx
			a.feedback = ""
			a.change(pageSources)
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
	a.feedback = ""
	if id >= pageHome && id <= pageAbout {
		if id == pageSources && a.sourceIndex < 0 && a.cfg.Topic != "" {
			a.sourceIndex = 0
		}
		a.change(id)
		return
	}
	if c := a.controls[id]; c != nil && c.kind == toggle {
		c.selected = !c.selected
		invalid(c.hwnd)
		return
	}
	if id >= idLang && id < idLang+len(i18n.Languages) {
		a.lang = i18n.Languages[id-idLang]
		a.layout()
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
		if a.ask("clear_confirm") {
			if err := a.history.Clear(); err != nil {
				a.warn("storage_error")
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
		if i := a.sourceIndex; i >= 0 && i < len(sources) && a.ask("remove_confirm") {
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
	case idRelease:
		shellExecute.Call(a.hwnd, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(app.Releases))), 0, 0, 1)
	}
}
func (a *window) save() {
	c := a.cfg
	index := a.sourceIndex
	switch a.page {
	case pageSources:
		src := c.Sources()
		s := config.Source{Topic: a.value(idTopic), Base: strings.TrimRight(a.value(idURL), "/")}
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
		c.Dark = a.checked(idDark)
		c.Hotkey = a.checked(idHotkey)
		c.LongToast = a.checked(idLong)
		c.CheckUpdates = a.checked(idUpdateAuto)
		c.Language = a.lang
	case pageRules:
		c.Rules = verification.Rules{Allow: a.value(idAllow), Aliases: a.value(idAliases), Extract: a.value(idExtract), Require: a.value(idRequire), Exclude: a.value(idExclude)}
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
		if page != pageSources {
			a.feedbackFor("saved", false)
		}
	}
}
func (a *window) enableHotkey() bool {
	ok, _, _ := registerHotKey.Call(a.hwnd, 1, 0x4003, 'V')
	a.hotkey = ok != 0
	return a.hotkey
}
func (a *window) commit(c config.Config) bool {
	if err := c.Validate(); err != nil {
		a.warn(err.Error())
		return false
	}
	old := a.cfg
	wantsKey := c.Hotkey && !a.hotkey
	if wantsKey && !a.enableHotkey() {
		a.warn("hotkey_error")
		return false
	}
	rollbackKey := func() {
		if wantsKey {
			unregisterHotKey.Call(a.hwnd, 1)
			a.hotkey = false
		}
	}
	if c.AutoStart != old.AutoStart {
		if err := startup.Set(c.AutoStart); err != nil {
			rollbackKey()
			a.warn("startup_error")
			return false
		}
	}
	if err := c.Save(a.dir); err != nil {
		rollbackKey()
		if c.AutoStart != old.AutoStart {
			_ = startup.Set(old.AutoStart)
		}
		a.log.Record(storage.SaveFailed)
		a.warn("storage_error")
		return false
	}
	if !c.Hotkey && a.hotkey {
		unregisterHotKey.Call(a.hwnd, 1)
		a.hotkey = false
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
		}
	}
	a.cfg = c
	a.receiver.Parser, _ = c.Rules.Compile()
	if c.Language != old.Language || c.Dark != old.Dark {
		a.t = i18n.Load(c.Language)
		a.updateText = ""
		a.dropTheme()
		a.newTheme()
	}
	if !slices.Equal(c.Sources(), old.Sources()) || c.Heartbeat != old.Heartbeat || c.Retry != old.Retry || c.MaxRetries != old.MaxRetries {
		a.paused = false
		a.restart()
	}
	if c.CheckUpdates != old.CheckUpdates {
		a.scheduleUpdates()
	}
	return true
}
