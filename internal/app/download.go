package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

const (
	attempts    = 4
	idleTimeout = 45 * time.Second
)

var (
	ErrNetwork  = errors.New("release transfer interrupted")
	ErrHTTP     = errors.New("release server returned an error")
	ErrSize     = errors.New("release size or range mismatch")
	ErrChecksum = errors.New("release checksum mismatch")
	ErrProgram  = errors.New("unexpected architecture, version or program")
	ErrRedirect = errors.New("untrusted release redirect")
)

// Do not pass signed redirect URLs, response bodies or transport errors to
// the UI. File is one of the exact asset names selected by check.
type DownloadError struct {
	File   string
	Status int
	Err    error
}

func (e *DownloadError) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("%s: HTTP %d", e.File, e.Status)
	}
	return e.File + ": " + e.Err.Error()
}
func (e *DownloadError) Unwrap() error { return e.Err }

type Progress struct {
	Manifest        bool
	Attempt         int
	Received, Total int64
}

func (r Release) get(ctx context.Context, c *http.Client, a asset, report func(Progress)) ([]byte, error) {
	if a.Size <= 0 || a.Size > maxDownload || (a.Name == sumsName && a.Size > 64<<10) {
		return nil, &DownloadError{File: a.Name, Err: ErrSize}
	}
	// One extra byte catches an oversized response even without Content-Length.
	buf := make([]byte, a.Size+1)
	n := 0
	// The metadata request already established that api.github.com works.
	// Prefer it, then switch routes if the selected one makes no progress.
	useAPI := a.ID > 0
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Second << (attempt - 2)):
			}
		}
		endpoint := Releases + "/download/" + r.Tag + "/" + a.Name
		if useAPI {
			endpoint = releaseAPI + "/assets/" + strconv.FormatInt(a.ID, 10)
		}
		// Limit window messages on fast transfers. Never update a widget
		// directly from the download goroutine.
		lastPercent := -1
		publish := func(received int) {
			percent := int64(received) * 100 / a.Size
			if report != nil && int(percent) != lastPercent {
				lastPercent = int(percent)
				report(Progress{Manifest: a.Name == sumsName, Attempt: attempt, Received: int64(received), Total: a.Size})
			}
		}
		publish(n)
		before := n
		var err error
		n, err = readAsset(ctx, c, endpoint, a, buf, n, publish, idleTimeout)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err == nil {
			if "sha256:"+digest(buf[:n]) != a.Digest {
				return nil, &DownloadError{File: a.Name, Err: ErrChecksum}
			}
			return buf[:n], nil
		}
		if attempt == attempts || !retryable(err) {
			return nil, err
		}
		if int64(n) >= a.Size {
			n = 0
		}
		if n <= before && a.ID > 0 {
			useAPI = !useAPI
		}
	}
}

func retryable(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrNetwork) {
		return true
	}
	var d *DownloadError
	if !errors.As(err, &d) || d.Err != ErrHTTP {
		return false
	}
	switch d.Status {
	case 403, 404, 408, 416, 500, 502, 503, 504:
		return true
	}
	return false
}

// readAsset retains only the bytes from this update. A new request gets a
// new signed URL. Range support is optional: a complete 200 replaces the
// partial data, and a 206 must cover the exact remainder of the same asset.
func readAsset(parent context.Context, c *http.Client, endpoint string, a asset, buf []byte, offset int, publish func(int), idle time.Duration) (int, error) {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	timer := time.AfterFunc(idle, func() { cancel(context.DeadlineExceeded) })
	defer timer.Stop()
	fail := func(reason error) error { return &DownloadError{File: a.Name, Err: reason} }
	networkError := func(err error) error {
		if parent.Err() != nil {
			return parent.Err()
		}
		if errors.Is(err, errInvalid) {
			return fail(ErrRedirect)
		}
		var timeout net.Error
		if errors.Is(context.Cause(ctx), context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()) {
			return fail(context.DeadlineExceeded)
		}
		return fail(ErrNetwork)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return offset, fail(ErrRedirect)
	}
	req.Header.Set("User-Agent", "CodeLink/"+Version)
	req.Header.Set("Accept", "application/octet-stream")
	req.Header.Set("Accept-Encoding", "identity")
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := c.Do(req)
	if err != nil {
		return offset, networkError(err)
	}
	defer resp.Body.Close()
	timer.Reset(idle)
	switch resp.StatusCode {
	case http.StatusOK:
		if offset != 0 {
			offset = 0
			publish(0)
		}
	case http.StatusPartialContent:
		expected := fmt.Sprintf("bytes %d-%d/%d", offset, a.Size-1, a.Size)
		if offset == 0 || resp.Header.Get("Content-Range") != expected {
			return offset, fail(ErrSize)
		}
	default:
		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
			offset = 0
		}
		return offset, &DownloadError{File: a.Name, Status: resp.StatusCode, Err: ErrHTTP}
	}
	if resp.ContentLength > a.Size-int64(offset) {
		return offset, fail(ErrSize)
	}
	for {
		count, err := resp.Body.Read(buf[offset:])
		if count > 0 {
			offset += count
			if int64(offset) > a.Size {
				return offset, fail(ErrSize)
			}
			timer.Reset(idle)
			publish(offset)
		}
		if err == io.EOF && int64(offset) == a.Size {
			return offset, nil
		}
		if err != nil {
			return offset, networkError(err)
		}
		if ctx.Err() != nil {
			return offset, networkError(ctx.Err())
		}
	}
}
