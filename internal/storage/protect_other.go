//go:build !windows

package storage

import "errors"

// Other platforms can run protocol and parser tests but must never fall back
// to writing unprotected SMS history.
var errNoDPAPI = errors.New("Windows DPAPI required")

func Seal([]byte) (string, error)   { return "", errNoDPAPI }
func Unseal(string) ([]byte, error) { return nil, errNoDPAPI }
