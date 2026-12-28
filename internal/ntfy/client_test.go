package ntfy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	wire := ": comment\r\n\r\nevent: keepalive\ndata: {\"event\":\"keepalive\"}\n\ndata: bad\n\ndata: {\"event\":\"message\",\ndata: \"id\":\"a\",\"message\":\"hello\"}\n\ndata: {\"event\":\"message\",\"message\":\"incomplete\"}\n"
	var events []Event
	touched := 0
	err := scan(strings.NewReader(wire), func() { touched++ }, func(e Event) { events = append(events, e) })
	if err != io.EOF || len(events) != 3 || events[2].Body != "hello" || events[2].ID != "a" || touched < 8 {
		t.Fatal(err, events, touched)
	}
	for _, e := range events[:2] {
		if e.State != Heartbeat || e.At.IsZero() || e.Body != "" {
			t.Fatal("missing heartbeat timestamp", e)
		}
	}
	if err := scan(strings.NewReader(strings.Repeat("data: abc\n", maxFrame/2)), func() {}, func(Event) {}); err == io.EOF {
		t.Fatal("no frame limit")
	}
}
func TestBudgetAndCancel(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(503) }))
	defer s.Close()
	c := Client{URL: s.URL, Heartbeat: time.Second, Retry: time.Millisecond, Retries: 2}
	state := ""
	c.Run(t.Context(), func(e Event) { state = e.State })
	if state != Stopped || calls.Load() != 3 {
		t.Fatal(state, calls.Load())
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	c.Retry = time.Hour
	c.Run(ctx, func(e Event) {
		if e.State == Waiting {
			cancel()
		}
	})
	if ctx.Err() != context.Canceled || calls.Load() != 4 {
		t.Fatal("retry did not cancel")
	}
}

func TestKeepaliveThenStall(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Accept") != "text/event-stream" {
			t.Error("headers")
		}
		if calls.Add(1) != 1 {
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		for i := 0; i < 9; i++ {
			fmt.Fprint(w, ": pulse\n\n")
			w.(http.Flusher).Flush()
			time.Sleep(40 * time.Millisecond)
		}
		fmt.Fprint(w, "data: {\"event\":\"message\",\"message\":\"ok\"}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer s.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	c := Client{URL: s.URL, Token: "test", Heartbeat: 120 * time.Millisecond, Retry: time.Millisecond, Retries: 1}
	var states []string
	pulses := 0
	c.Run(ctx, func(e Event) {
		if e.State == Heartbeat {
			pulses++
			return
		}
		states = append(states, e.State)
	})
	if pulses != 9 || strings.Join(states, ",") != "connecting,connected,message,retrying,connecting,stopped" {
		t.Fatal(states)
	}
}

func TestNoRedirect(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Error("followed redirect")
		}
		http.Redirect(w, r, "/other", 302)
	}))
	defer s.Close()
	c := Client{URL: s.URL, Token: "test", Heartbeat: time.Second}
	c.Run(t.Context(), func(Event) {})
}
