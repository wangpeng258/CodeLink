package app

import (
	"debug/buildinfo"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Install only replaces the running CodeLink executable. The caller exits the
// old message loop after a successful launch. The new instance waits for it.
func (p *Package) Install(show bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if tag, err := newer(p.tag, Version); err != nil || tag == "" || !validImage(p.image, runtime.GOARCH, p.tag) {
		return errIntegrity
	}
	return p.replace(exe, func() error {
		proc, err := launchUpdated(exe, show)
		if err != nil {
			return err
		}
		_ = proc.Release()
		return nil
	})
}

// os/exec supplies the three standard handles Windows requires even when
// CodeLink was launched from Explorer with no console attached.
func launchUpdated(exe string, show bool) (*os.Process, error) {
	args := []string{"--after-update"}
	if show {
		args = append(args, "--show")
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Process, nil
}

// The same-directory renames work with an in-use Windows image. We do not
// request elevation. Keep a known CodeLink backup for manual recovery.
func (p *Package) replace(exe string, start func() error) error {
	if !strings.EqualFold(filepath.Ext(exe), ".exe") || len(p.image) == 0 || digest(p.image) != p.hash {
		return errIntegrity
	}
	backup := exe + ".previous"
	if st, err := os.Lstat(backup); err == nil {
		if !st.Mode().IsRegular() {
			return errIntegrity
		}
		info, err := buildinfo.ReadFile(backup)
		if err != nil || info.Path != commandPath {
			return errors.New("backup path is already in use")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".CodeLink-*.tmp")
	if err != nil {
		return err
	}
	path := tmp.Name()
	defer os.Remove(path)
	if _, err = tmp.Write(p.image); err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = os.Rename(exe, backup); err != nil {
		return err
	}
	rollback := func(cause error) error { return errors.Join(cause, os.Rename(backup, exe)) }
	if err = os.Rename(path, exe); err != nil {
		return rollback(err)
	}
	// Re-read the installed file before handing over. No downloaded path or
	// release-supplied arguments are used for process creation.
	if err = verifyFile(exe, p.hash); err != nil {
		return rollback(err)
	}
	if err = start(); err != nil {
		return rollback(err)
	}
	return nil
}
func verifyFile(path, hash string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxDownload+1))
	if err != nil || len(data) > maxDownload || digest(data) != hash {
		return errIntegrity
	}
	return nil
}
