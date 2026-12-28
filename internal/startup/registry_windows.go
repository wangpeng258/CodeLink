package startup

import (
	"errors"
	"golang.org/x/sys/windows/registry"
	"os"
	"strings"
)

const path = `Software\Microsoft\Windows\CurrentVersion\Run`
const name = "CodeLink"

func command() (string, error) {
	exe, err := os.Executable()
	return `"` + exe + `" --tray`, err
}

func Enabled() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	cmd, err := command()
	if err != nil {
		return false, err
	}
	// Refresh a moved portable executable if its entry still exists.
	if !strings.EqualFold(v, cmd) {
		return true, Set(true)
	}
	return true, nil
}
func Set(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		err = k.DeleteValue(name)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	cmd, err := command()
	if err != nil {
		return err
	}
	return k.SetStringValue(name, cmd)
}
