package config

import (
	"encoding/base64"
	"errors"
	"golang.org/x/sys/windows"
	"strings"
	"unsafe"
)

func Protect(token string) (string, error) {
	if token == "" {
		return "", nil
	}
	if len(token) > 2048 || strings.IndexFunc(token, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return "", errors.New("token_invalid")
	}
	b := []byte(token)
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return base64.StdEncoding.EncodeToString(unsafe.Slice(out.Data, out.Size)), nil
}
func (s Source) Token() (string, error) {
	if s.Protected == "" {
		return "", nil
	}
	b, err := base64.StdEncoding.DecodeString(s.Protected)
	if err != nil || len(b) == 0 {
		return "", errors.New("token_invalid")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	buf := unsafe.Slice(out.Data, out.Size)
	defer clear(buf)
	return string(buf), nil
}
