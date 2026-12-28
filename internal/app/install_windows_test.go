package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// build.ps1 feeds the real, just-linked artifact to a simulated release.
// No network requests or changes to the installed client are made.
func TestAssembledUpdate(t *testing.T) {
	path := os.Getenv("CODELINK_TEST_EXE")
	arch := os.Getenv("CODELINK_TEST_ARCH")
	if path == "" {
		t.Skip("runs after linking")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, files := fixture(t, arch, data)
	pkg, err := r.download(t.Context(), fakeGitHub(t, files), arch, nil)
	if err != nil {
		t.Fatal("freshly built release rejected", err)
	}
	wrong := "arm64"
	if arch == "arm64" {
		wrong = "amd64"
	}
	if validImage(data, wrong, r.Tag) || validImage(data, arch, "v0.0.1") {
		t.Fatal("version or architecture mismatch")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "CodeLink 测试.exe")
	original := []byte("old build")
	if err = os.WriteFile(target, original, 0600); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("simulated launch failure")
	if err = pkg.replace(target, func() error { return failure }); !errors.Is(err, failure) {
		t.Fatalf("launch failure not propagated: %v", err)
	}
	if verifyFile(target, digest(original)) != nil {
		t.Fatal("rollback failed")
	}
	if err = pkg.replace(target, func() error { return verifyFile(target, pkg.hash) }); err != nil {
		t.Fatal(err)
	}
	if verifyFile(target+".previous", digest(original)) != nil {
		t.Fatal("missing backup")
	}
	if pkg.replace(target, func() error { t.Fatal("unexpected launch"); return nil }) == nil {
		t.Fatal("overwrote unrelated backup")
	}
}

func TestMain(m *testing.M) {
	// A test-only stand-in for the newly launched GUI. A bad handoff must
	// fail instead of starting the full test suite recursively.
	if len(os.Args) > 1 && os.Args[1] == "--after-update" {
		if len(os.Args) == 3 && os.Args[2] == "--show" && filepath.Base(os.Args[0]) == "test-swap.exe" {
			os.Exit(0)
		}
		os.Exit(2)
	}
	os.Exit(m.Run())
}

// Exercise the Windows in-use executable rename with an isolated copy of
// this test runner, never the installed application.
func TestRunningImageRename(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if child := os.Getenv("CODELINK_TEST_SWAP"); child != "" {
		if !strings.EqualFold(child, path) || filepath.Base(path) != "test-swap.exe" {
			t.Fatal("invalid child test path")
		}
		pkg := Package{image: data, hash: digest(data)}
		if err := pkg.replace(path, func() error {
			proc, err := launchUpdated(path, true)
			if err != nil {
				return err
			}
			state, err := proc.Wait()
			if err != nil {
				return err
			}
			if !state.Success() {
				return errors.New("updated launch failed")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return
	}
	target := filepath.Join(t.TempDir(), "test-swap.exe")
	if err = os.WriteFile(target, data, 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), target, "-test.run=^TestRunningImageRename$")
	cmd.Env = append(os.Environ(), "CODELINK_TEST_SWAP="+target)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("running image: %s (%v)", out, err)
	}
	if verifyFile(target, digest(data)) != nil || verifyFile(target+".previous", digest(data)) != nil {
		t.Fatal("swap did not preserve both executables")
	}
}
