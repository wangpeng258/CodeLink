package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var Version = "1.2.0"

const Releases = "https://github.com/wangpeng258/CodeLink/releases"
const latest = "https://api.github.com/repos/wangpeng258/CodeLink/releases/latest"

// Check can only read a version number. It never follows links from the response.
func Check(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", latest, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	h := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := h.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return "", nil
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&release) != nil {
		return "", errors.New("update unavailable")
	}
	return newer(release.Tag, Version)
}
func newer(tag, current string) (string, error) {
	a, b := strings.Split(strings.TrimPrefix(tag, "v"), "."), strings.Split(current, ".")
	if len(a) != 3 || len(b) != 3 {
		return "", errors.New("invalid version")
	}
	comp := 0
	for i := range a {
		x, e := strconv.ParseUint(a[i], 10, 32)
		y, f := strconv.ParseUint(b[i], 10, 32)
		if e != nil || f != nil {
			return "", errors.New("invalid version")
		}
		if comp == 0 && x != y {
			if x > y {
				comp = 1
			} else {
				comp = -1
			}
		}
	}
	if comp > 0 {
		return tag, nil
	}
	return "", nil
}
