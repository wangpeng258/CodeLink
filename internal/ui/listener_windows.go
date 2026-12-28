package ui

import (
	"context"
	"time"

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
	generation int
	index      int
	event      ntfy.Event
	update     *updateResult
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
	// Retain the latest real heartbeat across pauses and reconnects. Endpoint
	// keys prevent a removed subscription's time from following its row index.
	times := make(map[string]time.Time, len(sources))
	for _, src := range sources {
		times[src.Endpoint()] = a.heartbeats[src.Endpoint()]
	}
	a.heartbeats = times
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
			client := ntfy.Client{URL: s.Endpoint() + "/sse", Token: token, Heartbeat: time.Duration(a.cfg.Heartbeat) * time.Second, Retry: time.Duration(a.cfg.Retry) * time.Second, Retries: a.cfg.MaxRetries}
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
			if d.update != nil {
				a.showUpdate(*d.update)
				if a.ctx.Err() != nil {
					return
				}
				continue
			}
			if d.generation != a.generation || d.index >= len(a.states) {
				continue
			}
			e := d.event
			src := a.cfg.Sources()[d.index]
			switch e.State {
			case ntfy.Heartbeat:
				prev := a.heartbeats[src.Endpoint()]
				a.heartbeats[src.Endpoint()] = e.At
				if a.page == pageSources && prev.Unix() != e.At.Unix() {
					a.layout()
				}
			case ntfy.Message:
				v, ok := a.receiver.Accept(src.Endpoint(), e.ID, e.Body, a.cfg.DuplicateSeconds, time.Now())
				if ok {
					entry := history.New(v.Sender, v.Code)
					entry.Body = v.Body
					a.receive(entry, v.Repeated)
				}
			default:
				a.states[d.index] = e.State
				if e.State == ntfy.Stopped {
					a.log.Record(storage.Paused)
					a.alert("CodeLink · "+src.Name(), a.t["retry_note"])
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
func (a *window) receive(e history.Entry, repeated bool) {
	deliver := e.Code != "" && !repeated
	note := ""
	if deliver && a.cfg.AutoCopy {
		e.Copied = a.copyCode(e.Code)
		note = "\n" + a.t["copied"]
		if !e.Copied {
			note = "\n" + a.t["copy_failed"]
		}
	}
	if deliver {
		a.latest = e
		// The latest-code card needs no copy of the full SMS.
		a.latest.Body = ""
	}
	if err := a.history.Add(e); err != nil {
		a.log.Record(storage.SaveFailed)
		a.feedbackFor("storage_error", true)
	}
	if a.page == pageHome {
		send(a.hw(idList), lbSetSel, ^uintptr(0), 0)
	}
	if deliver {
		a.alert(a.t["received"]+" · "+a.sender(e.Sender), e.Code+"     "+e.At.Format("15:04:05")+note)
	}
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
func (a *window) timer(id uintptr) {
	if id != timerUpdate {
		killTimer.Call(a.hwnd, id)
	}
	switch id {
	case timerClear:
		clipboard.Clear(a.hwnd, a.clipSeq)
		a.clipSeq = 0
		a.autoRestart()
	case timerFeedback:
		a.feedback = ""
		a.layout()
	case timerUpdate:
		if a.cfg.CheckUpdates {
			a.checkUpdate(true)
		}
	}
}
