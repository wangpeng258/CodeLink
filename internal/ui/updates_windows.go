package ui

import (
	"context"
	"errors"
	"fmt"

	"github.com/wangpeng258/CodeLink/internal/app"
	"github.com/wangpeng258/CodeLink/internal/clipboard"
)

type updateState struct {
	generation int
	detail     string
	progress   app.Progress
	key        string
	busy       bool
	release    app.Release
	ready      *app.Package
	cancel     context.CancelFunc
}
type updateResult struct {
	generation       int
	manual, download bool
	progress         *app.Progress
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
	u.progress = app.Progress{}
	u.detail = ""
	u.generation++
	var ctx context.Context
	ctx, u.cancel = context.WithCancel(a.ctx)
	result := updateResult{generation: u.generation, manual: manual, download: true, release: u.release}
	a.layout()
	a.workers.Go(func() {
		result.pkg, result.err = result.release.Download(ctx, func(p app.Progress) {
			a.queue(ctx, delivery{update: &updateResult{generation: result.generation, progress: &p}})
		})
		a.queue(ctx, delivery{update: &result})
	})
}
func (a *window) cancelDownload() {
	u := &a.updates
	if !u.busy || u.key != "downloading" {
		return
	}
	if u.cancel != nil {
		u.cancel()
	}
	// A queued success from the abandoned request must never install.
	*u = updateState{generation: u.generation + 1, key: "download_cancelled", release: u.release}
	a.layout()
}

func downloadFailure(err error) (string, string) {
	var failure *app.DownloadError
	detail := ""
	if errors.As(err, &failure) {
		detail = "EXE"
		if failure.File == "SHA256SUMS.txt" {
			detail = failure.File
		}
		if failure.Status != 0 {
			detail += fmt.Sprintf(" · HTTP %d", failure.Status)
		}
	}
	key := "download_error"
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		key = "timeout_error"
	case errors.Is(err, app.ErrHTTP):
		key = "http_error"
	case errors.Is(err, app.ErrChecksum):
		key = "checksum_error"
	case errors.Is(err, app.ErrSize):
		key = "size_error"
	case errors.Is(err, app.ErrProgram):
		key = "program_error"
	case errors.Is(err, app.ErrRedirect):
		key = "redirect_error"
	}
	return key, detail
}

func (a *window) updateStatus() string {
	u := &a.updates
	if u.key == "" {
		return a.t["check_hint"]
	}
	status := a.t[u.key]
	if u.key == "downloading" && u.progress.Total > 0 {
		p := u.progress
		if p.Manifest {
			status = a.t["fetch_manifest"]
		} else {
			status += fmt.Sprintf("   %d%%    %.1f / %.1f MiB", p.Received*100/p.Total, float64(p.Received)/(1<<20), float64(p.Total)/(1<<20))
		}
		if p.Attempt > 1 {
			status += fmt.Sprintf("   "+a.t["try_number"], p.Attempt)
		}
	}
	if u.detail != "" {
		status += "   " + u.detail
	}
	if u.release.Tag != "" {
		status += "   " + u.release.Tag
	}
	return status
}

func (a *window) showUpdate(d updateResult) {
	u := &a.updates
	if u.generation != d.generation {
		return
	}
	if d.progress != nil {
		if u.busy && u.key == "downloading" {
			u.progress = *d.progress
			if a.page == pageAbout {
				a.layout()
			}
		}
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
			u.key, u.detail = downloadFailure(d.err)
			if !d.manual {
				a.alert("CodeLink", a.updateStatus())
			}
		}
	case d.download:
		u.ready = d.pkg
		u.key = "update_ready"
		if d.manual && !a.dirty {
			a.installUpdate(true)
			return
		}
		if d.manual {
			u.key = "ready_manual"
		} else if a.autoRestart() {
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
