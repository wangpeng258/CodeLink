package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	Version     = "1.3.0"
	Project     = "https://github.com/wangpeng258/CodeLink"
	Releases    = Project + "/releases"
	latest      = "https://api.github.com/repos/wangpeng258/CodeLink/releases/latest"
	commandPath = "github.com/wangpeng258/CodeLink/cmd/codelink"
	maxDownload = 48 << 20
	sumsName    = "SHA256SUMS.txt"
)

var (
	errInvalid   = errors.New("invalid CodeLink release")
	errIntegrity = errors.New("invalid CodeLink release asset")
)

type asset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	State  string `json:"state"`
	Digest string `json:"digest"`
}
type releaseInfo struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

// No URL or command line from the JSON response is ever followed.
type Release struct {
	Tag           string
	program, sums asset
}

func (r Release) CanInstall() bool { return r.program.Name != "" && r.sums.Name != "" }
func Check(ctx context.Context) (Release, error) {
	return check(ctx, &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, Version, runtime.GOARCH)
}
func check(ctx context.Context, client *http.Client, current, arch string) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latest, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "CodeLink/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Release{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return Release{}, errInvalid
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	var info releaseInfo
	if err != nil || len(body) > 1<<20 || json.Unmarshal(body, &info) != nil {
		return Release{}, errInvalid
	}
	if info.Draft || info.Prerelease {
		return Release{}, nil
	}
	tag, err := newer(info.Tag, current)
	if err != nil || tag == "" {
		return Release{}, err
	}
	r := Release{Tag: tag}
	name := "CodeLink-" + tag + "-windows-" + arch + ".exe"
	for _, a := range info.Assets {
		if a.State != "uploaded" || a.Size <= 0 || a.Size > maxDownload || !strings.HasPrefix(a.Digest, "sha256:") || len(a.Digest) != 71 {
			continue
		}
		if _, err := hex.DecodeString(a.Digest[7:]); err != nil {
			continue
		}
		switch a.Name {
		case name:
			if r.program.Name != "" {
				return Release{}, errInvalid
			}
			r.program = a
		case sumsName:
			if r.sums.Name != "" || a.Size > 64<<10 {
				return Release{}, errInvalid
			}
			r.sums = a
		}
	}
	return r, nil
}
func newer(tag, current string) (string, error) {
	if !strings.HasPrefix(tag, "v") {
		return "", errInvalid
	}
	a, b := strings.Split(tag[1:], "."), strings.Split(current, ".")
	if len(a) != 3 || len(b) != 3 {
		return "", errInvalid
	}
	comp := 0
	for i := range a {
		x, e := strconv.ParseUint(a[i], 10, 32)
		y, f := strconv.ParseUint(b[i], 10, 32)
		if e != nil || f != nil || strconv.FormatUint(x, 10) != a[i] {
			return "", errInvalid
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

func redirect(req *http.Request, via []*http.Request) error {
	u := req.URL
	if len(via) > 4 || u.Scheme != "https" || u.User != nil {
		return errInvalid
	}
	switch u.Host {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return nil
	default:
		return errInvalid
	}
}
func digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func (r Release) get(ctx context.Context, c *http.Client, a asset) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, Releases+"/download/"+r.Tag+"/"+a.Name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "CodeLink/"+Version)
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > a.Size {
		return nil, errIntegrity
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, a.Size+1))
	if err != nil || int64(len(b)) != a.Size || "sha256:"+digest(b) != a.Digest {
		return nil, errIntegrity
	}
	return b, nil
}

// Package is opaque to the UI. It can only install the exact bytes checked here.
type Package struct {
	image     []byte
	tag, hash string
}

func (r Release) Download(ctx context.Context) (*Package, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	return r.download(ctx, &http.Client{CheckRedirect: redirect}, runtime.GOARCH)
}
func (r Release) download(ctx context.Context, client *http.Client, arch string) (*Package, error) {
	if !r.CanInstall() {
		return nil, errIntegrity
	}
	list, err := r.get(ctx, client, r.sums)
	if err != nil {
		return nil, err
	}
	hash := strings.TrimPrefix(r.program.Digest, "sha256:")
	matches := 0
	for _, line := range strings.Split(string(list), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[1] == r.program.Name {
			if f[0] != hash {
				return nil, errIntegrity
			}
			matches++
		}
	}
	if matches != 1 {
		return nil, errIntegrity
	}
	data, err := r.get(ctx, client, r.program)
	if err != nil {
		return nil, err
	}
	if !validImage(data, arch, r.Tag) {
		return nil, errIntegrity
	}
	return &Package{image: data, tag: r.Tag, hash: hash}, nil
}

func validImage(data []byte, arch, tag string) bool {
	machine := map[string]uint16{"amd64": pe.IMAGE_FILE_MACHINE_AMD64, "arm64": pe.IMAGE_FILE_MACHINE_ARM64}[arch]
	if machine == 0 {
		return false
	}
	info, err := buildinfo.Read(bytes.NewReader(data))
	if err != nil || info.Path != commandPath {
		return false
	}
	file, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		return false
	}
	defer file.Close()
	h, ok := file.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || h.Subsystem != 2 || file.Machine != machine || file.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return false
	}
	section := file.Section(".rsrc")
	if section == nil || section.Size > maxDownload {
		return false
	}
	manifest, err := section.Data()
	id := `<assemblyIdentity name="Wangpeng258.CodeLink" version="` + strings.TrimPrefix(tag, "v") + `.0"`
	return err == nil && bytes.Contains(manifest, []byte(id))
}
