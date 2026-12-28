// Package ntfy runs a cancellable SSE subscription. Each source has its own
// watchdog and retry budget. The event sink must hand off work to the UI.
package ntfy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
)

const (
	Connecting = "connecting"
	Connected  = "connected"
	Waiting    = "retrying"
	Stopped    = "stopped"
	Message    = "message"
	Heartbeat  = "keepalive"
)

type Event struct {
	State   string
	At      time.Time
	ID      string
	Body    string
	Attempt int
}
type Client struct {
	URL, Token       string
	Heartbeat, Retry time.Duration
	Retries          int
	HTTP             *http.Client
}

// A healthy, quiet connection can be kept alive by comments alone. An
// incomplete response or a server that never sends headers must also time out.
func (c Client) listen(ctx context.Context, emit func(Event)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	watchdog := time.AfterFunc(2*c.Heartbeat, cancel)
	defer watchdog.Stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	var h http.Client
	if c.HTTP != nil {
		h = *c.HTTP
	}
	// Prevent leaking topics or a bearer token on redirects.
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := h.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	typ, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK || typ != "text/event-stream" {
		return errors.New("invalid SSE response")
	}
	watchdog.Reset(2 * c.Heartbeat)
	emit(Event{State: Connected})
	return scan(resp.Body, func() { watchdog.Reset(2 * c.Heartbeat) }, emit)
}
func (c Client) Run(ctx context.Context, emit func(Event)) {
	failures := 0
	for ctx.Err() == nil {
		emit(Event{State: Connecting})
		_ = c.listen(ctx, func(e Event) {
			if e.State == Connected {
				failures = 0
			}
			if ctx.Err() == nil {
				emit(e)
			}
		})
		if ctx.Err() != nil {
			return
		}
		failures++
		if failures > c.Retries {
			emit(Event{State: Stopped})
			return
		}
		emit(Event{State: Waiting, Attempt: failures})
		t := time.NewTimer(c.Retry)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}
}

const maxFrame = 128 << 10

func scan(r io.Reader, touch func(), emit func(Event)) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), maxFrame)
	var data strings.Builder
	var kind string
	for sc.Scan() {
		touch()
		line := sc.Text()
		if line == "" {
			if data.Len() > 0 && (kind == "" || kind == Message || kind == Heartbeat) {
				var v struct{ Event, ID, Message, Encoding string }
				if json.Unmarshal([]byte(data.String()), &v) == nil && (kind == "" || kind == v.Event) {
					switch v.Event {
					case Heartbeat:
						emit(Event{State: Heartbeat, At: time.Now()})
					case Message:
						if v.Encoding == "" && v.Message != "" {
							emit(Event{State: Message, ID: v.ID, Body: v.Message})
						}
					}
				}
			}
			data.Reset()
			kind = ""
			continue
		}
		if strings.HasPrefix(line, ":") {
			// Some SSE proxies send comment heartbeats between events.
			emit(Event{State: Heartbeat, At: time.Now()})
			continue
		}
		key, val, _ := strings.Cut(line, ":")
		val = strings.TrimPrefix(val, " ")
		switch key {
		case "event":
			kind = val
		case "data":
			if data.Len()+len(val)+1 > maxFrame {
				return errors.New("oversized SSE frame")
			}
			data.WriteString(val)
			data.WriteByte('\n')
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return io.EOF
}
