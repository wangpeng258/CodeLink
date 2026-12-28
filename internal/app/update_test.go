package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func fakeGitHub(t *testing.T, files map[string][]byte) *http.Client {
	t.Helper()
	return &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" || r.Header.Get("User-Agent") != "CodeLink/"+Version {
			t.Fatal("unexpected request")
		}
		data, ok := files[r.URL.String()]
		if !ok {
			t.Fatalf("unexpected URL: %q", r.URL)
		}
		status := 200
		if data == nil {
			status = 404
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(data)), ContentLength: int64(len(data)), Header: http.Header{}}, nil
	}), CheckRedirect: redirect}
}
func assetFor(name string, data []byte) asset {
	return asset{Name: name, State: "uploaded", Size: int64(len(data)), Digest: "sha256:" + digest(data)}
}
func fixture(t *testing.T, arch string, data []byte) (Release, map[string][]byte) {
	t.Helper()
	tag := "v" + Version
	name := "CodeLink-" + tag + "-windows-" + arch + ".exe"
	checks := []byte(fmt.Sprintf("%s  %s\r\n", digest(data), name))
	meta, err := json.Marshal(releaseInfo{Tag: tag, Assets: []asset{assetFor(sumsName, checks), assetFor(name, data)}})
	if err != nil {
		t.Fatal(err)
	}
	base := Releases + "/download/" + tag + "/"
	files := map[string][]byte{latest: meta, base + name: data, base + sumsName: checks}
	rel, err := check(t.Context(), fakeGitHub(t, files), "1.2.0", arch)
	if err != nil || !rel.CanInstall() || rel.Tag != tag {
		t.Fatal("missing installable update", err)
	}
	return rel, files
}
func TestReleasePolicy(t *testing.T) {
	for _, s := range []string{"v1.3.0-beta", "v1.02.3", "../v1.4.1", "1.4.0", "v1.4", "v1.4.1%2fapp", "v2.0.0+1"} {
		if _, err := newer(s, "1.2.0"); err == nil {
			t.Error("invalid version accepted", s)
		}
	}
	for _, s := range []string{"", `{"tag_name":"v1.2.0"}`, `{"tag_name":"v9.0.0","prerelease":true}`, `{"tag_name":"v9.0.0","draft":true}`} {
		var meta []byte
		if s != "" {
			meta = []byte(s)
		}
		result, err := check(t.Context(), fakeGitHub(t, map[string][]byte{latest: meta}), "1.2.0", "amd64")
		if err != nil || result.Tag != "" {
			t.Error("unexpected update", s)
		}
	}
	_, files := fixture(t, "amd64", []byte("fixture"))
	r, err := check(t.Context(), fakeGitHub(t, files), "1.2.0", "arm64")
	if err != nil || r.CanInstall() {
		t.Fatal("wrong architecture accepted")
	}
	files[latest] = []byte(`{"tag_name":"v2.0.0","assets":[{"name":"CodeLink-v2.0.0-windows-amd64.exe","state":"uploaded","size":1024,"browser_download_url":"https://example.org/file"}]}`)
	r, err = check(t.Context(), fakeGitHub(t, files), "1.2.0", "amd64")
	if err != nil || r.CanInstall() {
		t.Fatal("missing digests must prevent installation")
	}
	for _, s := range []string{"http://release-assets.githubusercontent.com/a", "https://github.com.evil.invalid/a", "https://example.org/a", "https://user@objects.githubusercontent.com/a", "https://objects.githubusercontent.com:9999/a"} {
		req, _ := http.NewRequest("GET", s, nil)
		if redirect(req, nil) == nil {
			t.Error("accepted redirect", s)
		}
	}
	req, _ := http.NewRequest("GET", "https://release-assets.githubusercontent.com/a", nil)
	if redirect(req, nil) != nil {
		t.Error("legitimate redirect blocked")
	}
}
func TestUpdateRejectsCorruption(t *testing.T) {
	arch := "amd64"
	r, files := fixture(t, arch, []byte("not an exe"))
	c := fakeGitHub(t, files)
	if _, err := r.download(t.Context(), c, arch, nil); err == nil {
		t.Fatal("not a PE image")
	}
	base := Releases + "/download/" + r.Tag + "/"
	files[base+r.program.Name] = []byte("corrupted!")
	if _, err := r.get(context.Background(), c, r.program, nil); err == nil {
		t.Fatal("digest mismatch accepted")
	}
	files[base+r.program.Name] = bytes.Repeat([]byte("X"), 200)
	if _, err := r.get(t.Context(), c, r.program, nil); err == nil {
		t.Fatal("incorrect size accepted")
	}
	bad := []byte(strings.Repeat("0", 64) + "  " + r.program.Name)
	r.sums = assetFor(sumsName, bad)
	files[base+sumsName] = bad
	delete(files, base+r.program.Name)
	if _, err := r.download(t.Context(), c, arch, nil); err == nil {
		t.Fatal("checksum disagreement accepted")
	}
}
