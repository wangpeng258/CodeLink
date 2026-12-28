package ui

import (
	"context"

	"github.com/wangpeng258/CodeLink/internal/app"
	"github.com/wangpeng258/CodeLink/internal/clipboard"
)

type updateState struct {
	generation int
	key        string
	busy       bool
	release    app.Release
	ready      *app.Package
	cancel     context.CancelFunc
}
type updateResult struct {
	generation       int
	manual, download bool
	release          app.Release
	pkg              *app.Package
	err              error
}

func (a *window) scheduleUpdates() {
	killTimer.Call(a.hwnd, timerUpdate)
	if a.updates.cancel != nil {
		a.updates.cancel()
	}
	a.updates = updateState{generation: a.updates.generation + 1}
	if a.cfg.CheckUpdates {
		a.checkUpdate(true)
		setTimer.Call(a.hwnd, timerUpdate, 86400000, 0)
	}
}

func (a *window) checkUpdate(auto bool) {
	u := &a.updates
	if u.busy || u.ready != nil {
		return
	}
	*u = updateState{generation: u.generation + 1, busy: true, key: "checking"}
	var ctx context.Context
	ctx, u.cancel = context.WithCancel(a.ctx)
	result := updateResult{generation: u.generation, manual: !auto}
	a.layout()
	a.workers.Go(func() {
		result.release, result.err = app.Check(ctx)
		a.queue(ctx, delivery{update: &result})
	})
}
func (a *window) downloadUpdate(manual bool) {
	u := &a.updates
	if u.busy || !u.release.CanInstall() {
		return
	}
	u.busy = true
	u.key = "downloading"
	u.generation++
	var ctx context.Context
	ctx, u.cancel = context.WithCancel(a.ctx)
	result := updateResult{generation: u.generation, manual: manual, download: true, release: u.release}
	a.layout()
	a.workers.Go(func() {
		result.pkg, result.err = result.release.Download(ctx)
		a.queue(ctx, delivery{update: &result})
	})
}
func (a *window) showUpdate(d updateResult) {
	u := &a.updates
	if u.generation != d.generation {
		return
	}
	if u.cancel != nil {
		u.cancel()
		u.cancel = nil
	}
	u.busy = false
	u.release = d.release
	switch {
	case d.err != nil:
		u.key = "update_error"
		if d.download {
			u.key = "download_error"
			if !d.manual {
				a.alert("CodeLink", a.t[u.key])
			}
		}
	case d.download:
		u.ready = d.pkg
		u.key = "update_ready"
		if d.manual {
			a.installUpdate(true)
			return
		}
		if a.autoRestart() {
			return
		}
		a.alert("CodeLink", a.t[u.key])
	case d.release.Tag == "":
		u.key = "current"
	default:
		u.key = "new_version"
		if !d.release.CanInstall() {
			u.key = "manual_release"
		}
		if !d.manual && a.cfg.CheckUpdates {
			if a.cfg.AutoInstall && d.release.CanInstall() {
				a.downloadUpdate(false)
				return
			}
			a.alert("CodeLink", a.t[u.key]+"  "+d.release.Tag)
		}
	}
	a.layout()
}

// Automatic restarts wait for the window to be hidden. Preserve unfinished
// settings and any outstanding clipboard cleanup until it has run.
func (a *window) autoRestart() bool {
	if a.updates.ready == nil || !a.cfg.AutoInstall || a.dirty || a.paused || a.cfg.ClearSeconds > 0 && a.clipSeq != 0 {
		return false
	}
	visible, _, _ := isWindowVisible.Call(a.hwnd)
	if visible != 0 {
		return false
	}
	a.installUpdate(false)
	return true
}
func (a *window) installUpdate(show bool) {
	u := &a.updates
	if u.ready == nil {
		return
	}
	pkg := u.ready
	u.ready = nil
	if err := pkg.Install(show); err != nil {
		u.key = "install_error"
		if show {
			a.warn(u.key)
		} else {
			a.alert("CodeLink", a.t[u.key])
		}
		a.layout()
		return
	}
	if a.cfg.ClearSeconds > 0 && a.clipSeq != 0 {
		clipboard.Clear(a.hwnd, a.clipSeq)
	}
	destroyWindow.Call(a.hwnd)
}
