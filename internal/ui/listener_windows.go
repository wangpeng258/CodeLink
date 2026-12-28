package ui

import (
	"context"
	"strings"
	"time"

	"github.com/wangpeng258/CodeLink/internal/app"
	"github.com/wangpeng258/CodeLink/internal/clipboard"
	"github.com/wangpeng258/CodeLink/internal/history"
	"github.com/wangpeng258/CodeLink/internal/notify"
	"github.com/wangpeng258/CodeLink/internal/ntfy"
	"github.com/wangpeng258/CodeLink/internal/storage"
)

const (
	timerClear = 1 + iota
	timerFeedback
	timerUpdate
)

type delivery struct {
	generation                 int
	index                      int
	event                      ntfy.Event
	updateDone, manual, failed bool
	version                    string
}

func (a *window) queue(ctx context.Context, d delivery) {
	select {
	case a.inbox <- d:
		post(a.hwnd, wmEvent)
	case <-ctx.Done():
	}
}
func (a *window) restart() {
	if a.stop != nil {
		a.stop()
	}
	a.generation++
	current := a.generation
	sources := a.cfg.Sources()
	a.states = make([]string, len(sources))
	if !a.paused {
		ctx, stop := context.WithCancel(a.ctx)
		a.stop = stop
		for i, s := range sources {
			token, err := s.Token()
			if err != nil {
				a.states[i] = ntfy.Stopped
				a.alert("CodeLink", a.t["token_invalid"])
				continue
			}
			client := ntfy.Client{URL: strings.TrimRight(s.Base, "/") + "/" + s.Topic + "/sse", Token: token, Heartbeat: time.Duration(a.cfg.Heartbeat) * time.Second, Retry: time.Duration(a.cfg.Retry) * time.Second, Retries: a.cfg.MaxRetries}
			a.workers.Go(func() {
				client.Run(ctx, func(e ntfy.Event) { a.queue(ctx, delivery{generation: current, index: i, event: e}) })
			})
		}
	}
	a.layout()
}
func (a *window) drain() {
	// Bound work per window message so input and paints stay responsive.
	for range 12 {
		select {
		case d := <-a.inbox:
			if d.updateDone {
				a.showUpdate(d)
				continue
			}
			if d.generation != a.generation || d.index >= len(a.states) {
				continue
			}
			e := d.event
			if e.State == ntfy.Message {
				src := a.cfg.Sources()[d.index]
				v, ok := a.receiver.Accept(src.Base+"/"+src.Topic, e.ID, e.Body, a.cfg.DuplicateSeconds, time.Now())
				if ok {
					a.receive(history.New(v.Sender, v.Code))
				}
			} else {
				a.states[d.index] = e.State
				if e.State == ntfy.Stopped {
					a.log.Record(storage.Paused)
					a.alert("CodeLink · "+a.cfg.Sources()[d.index].Host(), a.t["retry_note"])
				}
				a.layout()
			}
		default:
			return
		}
	}
}
func (a *window) alert(title, body string) {
	if a.toasts && notify.Show(title, body, a.cfg.LongToast) {
		return
	}
	if !a.tray {
		return
	}
	a.log.Record(storage.ToastFailed)
	a.balloon(title, body)
}
func (a *window) receive(e history.Entry) {
	note := ""
	if a.cfg.AutoCopy {
		e.Copied = a.copyCode(e.Code)
		note = "\n" + a.t["copied"]
		if !e.Copied {
			note = "\n" + a.t["copy_failed"]
		}
	}
	a.latest = e
	if err := a.history.Add(e); err != nil {
		a.log.Record(storage.SaveFailed)
		a.feedbackFor("storage_error", true)
	}
	a.alert(a.t["received"]+" · "+a.sender(e.Sender), e.Code+"     "+e.At.Format("15:04:05")+note)
	a.layout()
}
func (a *window) copyCode(code string) bool {
	seq, ok := clipboard.Copy(a.hwnd, code)
	if ok {
		killTimer.Call(a.hwnd, timerClear)
		a.clipSeq = seq
		if a.cfg.ClearSeconds > 0 {
			setTimer.Call(a.hwnd, timerClear, n(a.cfg.ClearSeconds*1000), 0)
		}
	}
	return ok
}
func (a *window) copyEntry(e history.Entry) {
	if e.Code == "" {
		return
	}
	if !a.copyCode(e.Code) {
		a.feedbackFor("copy_failed", true)
		return
	}
	if a.latest.ID == e.ID {
		a.latest.Copied = true
	}
	if err := a.history.Copied(e.ID); err != nil {
		a.log.Record(storage.SaveFailed)
		a.feedbackFor("storage_error", true)
		return
	}
	a.feedbackFor("copied", false)
}
func (a *window) copyRow() {
	i := a.selection()
	if i >= 0 && i < len(a.entries) {
		a.copyEntry(a.entries[i])
	}
}
func (a *window) scheduleUpdates() {
	killTimer.Call(a.hwnd, timerUpdate)
	if a.cfg.CheckUpdates {
		a.checkUpdate(true)
		setTimer.Call(a.hwnd, timerUpdate, 86400000, 0)
	}
}
func (a *window) checkUpdate(auto bool) {
	if a.checking {
		return
	}
	a.checking = true
	a.updateText = a.t["checking"]
	a.layout()
	a.workers.Go(func() {
		v, err := app.Check(a.ctx)
		a.queue(a.ctx, delivery{updateDone: true, manual: !auto, failed: err != nil, version: v})
	})
}
func (a *window) showUpdate(d delivery) {
	a.checking = false
	a.updateText = a.t["current"]
	if d.failed {
		a.updateText = a.t["update_error"]
	} else if d.version != "" {
		a.updateText = a.t["new_version"] + "  " + d.version
		if !d.manual && a.cfg.CheckUpdates {
			a.alert("CodeLink", a.updateText)
		}
	}
	a.layout()
}
func (a *window) timer(id uintptr) {
	if id != timerUpdate {
		killTimer.Call(a.hwnd, id)
	}
	switch id {
	case timerClear:
		clipboard.Clear(a.hwnd, a.clipSeq)
		a.clipSeq = 0
	case timerFeedback:
		a.feedback = ""
		a.layout()
	case timerUpdate:
		if a.cfg.CheckUpdates {
			a.checkUpdate(true)
		}
	}
}
