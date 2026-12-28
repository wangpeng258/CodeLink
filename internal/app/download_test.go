package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func response(code int, data []byte) *http.Response {
	return &http.Response{StatusCode: code, ContentLength: int64(len(data)), Body: io.NopCloser(bytes.NewReader(data)), Header: make(http.Header)}
}

func TestInterruptedDownload(t *testing.T) {
	data := []byte("0123456789")
	a := assetFor("fixture.exe", data)
	a.ID = 13271
	r := Release{Tag: "v1.4.0"}
	var calls int
	var resumed bool
	c := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Header.Get("Authorization") != "" || req.Header.Get("Accept-Encoding") != "identity" || req.Header.Get("Accept") != "application/octet-stream" {
			t.Fatal("unexpected headers")
		}
		switch calls {
		case 1:
			if req.URL.String() != releaseAPI+"/assets/13271" || req.Header.Get("Range") != "" {
				t.Fatal("bad initial URL")
			}
			resp := response(200, data[:4])
			resp.ContentLength = int64(len(data))
			return resp, nil
		case 2:
			if req.URL.String() != releaseAPI+"/assets/13271" || req.Header.Get("Range") != "bytes=4-" {
				t.Fatal("bad retry request", req.URL, req.Header.Get("Range"))
			}
			resp := response(206, data[4:])
			resp.Header.Set("Content-Range", "bytes 4-9/10")
			return resp, nil
		}
		t.Fatal("unexpected additional attempt")
		return nil, io.EOF
	})}
	var last Progress
	got, err := r.get(t.Context(), c, a, func(p Progress) {
		if p.Attempt == 2 && p.Received == 4 {
			resumed = true
		}
		last = p
	})
	if err != nil || !bytes.Equal(got, data) || calls != 2 || !resumed || last.Received != 10 || last.Total != 10 {
		t.Fatal("resume failed", err, last)
	}
}

func TestOfficialTransferFallback(t *testing.T) {
	data := []byte("fixture")
	a := assetFor("fixture.exe", data)
	a.ID = 40
	r := Release{Tag: "v1.4.0"}
	calls := 0
	c := &http.Client{Transport: roundTrip(func(q *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 && q.URL.String() == releaseAPI+"/assets/40" {
			return response(503, nil), nil
		}
		if calls != 2 || q.URL.String() != Releases+"/download/v1.4.0/fixture.exe" {
			t.Fatal("unexpected fallback URL", q.URL)
		}
		return response(200, data), nil
	})}
	got, err := r.get(t.Context(), c, a, nil)
	if err != nil || !bytes.Equal(got, data) || calls != 2 {
		t.Fatal("failed to use official web fallback", err)
	}
}

func TestRangeAndIntegrity(t *testing.T) {
	data := []byte("abcdefgh")
	a := assetFor("asset", data)
	for _, tc := range []struct {
		name     string
		response *http.Response
		header   string
		want     error
	}{
		{"server sends full file", response(200, data), "", nil},
		{"changed range", response(206, data[3:]), "bytes 4-7/8", ErrSize},
		{"changed size", response(206, data[3:]), "bytes 3-7/9", ErrSize},
		{"unbounded response", response(200, append(bytes.Clone(data), 'x')), "", ErrSize},
		{"http status", response(503, nil), "", ErrHTTP},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &http.Client{Transport: roundTrip(func(q *http.Request) (*http.Response, error) {
				if q.Header.Get("Range") != "bytes=3-" {
					t.Fatal("missing range")
				}
				tc.response.Header.Set("Content-Range", tc.header)
				tc.response.ContentLength = -1
				return tc.response, nil
			})}
			buf := make([]byte, len(data)+1)
			copy(buf, "old")
			n, err := readAsset(t.Context(), c, Releases, a, buf, 3, func(int) {}, time.Second)
			if !errors.Is(err, tc.want) || err == nil && !bytes.Equal(buf[:n], data) {
				t.Fatal("bad range handling", n, err)
			}
		})
	}
	var calls int
	r := Release{Tag: "v1.4.0"}
	c := &http.Client{Transport: roundTrip(func(q *http.Request) (*http.Response, error) {
		calls++
		return response(200, []byte("abcdefgh")), nil
	})}
	a.Digest = "sha256:" + strings.Repeat("0", 64)
	if _, err := r.get(t.Context(), c, a, nil); !errors.Is(err, ErrChecksum) || calls != 1 {
		t.Fatal("integrity error must stop immediately", err)
	}
}

func TestUpdateTimeoutCancelAndRedirect(t *testing.T) {
	a := assetFor("fixture.exe", []byte("fixture"))
	c := &http.Client{Transport: roundTrip(func(q *http.Request) (*http.Response, error) {
		<-q.Context().Done()
		return nil, q.Context().Err()
	})}
	_, err := readAsset(t.Context(), c, Releases, a, make([]byte, 8), 0, func(int) {}, 20*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) || !retryable(err) {
		t.Fatal("stall not classified", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	calls := 0
	c.Transport = roundTrip(func(q *http.Request) (*http.Response, error) {
		calls++
		cancel()
		return nil, io.ErrUnexpectedEOF
	})
	r := Release{Tag: "v1.4.0"}
	if _, err = r.get(ctx, c, a, nil); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal("canceled transfer restarted", err)
	}
	c.CheckRedirect = redirect
	c.Transport = roundTrip(func(q *http.Request) (*http.Response, error) {
		p := response(302, nil)
		p.Header.Set("Location", "https://untrusted.invalid/download?signature=private")
		return p, nil
	})
	if _, err = r.get(t.Context(), c, a, nil); !errors.Is(err, ErrRedirect) || retryable(err) || strings.Contains(err.Error(), "private") {
		t.Fatal("unexpected redirect result", err)
	}
}
