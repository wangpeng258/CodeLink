package config

import (
	"errors"
	"strings"

	"github.com/wangpeng258/CodeLink/internal/storage"
)

func Protect(token string) (string, error) {
	if token == "" {
		return "", nil
	}
	if len(token) > 2048 || strings.IndexFunc(token, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return "", errors.New("token_invalid")
	}
	b := []byte(token)
	defer clear(b)
	return storage.Seal(b)
}
func (s Source) Token() (string, error) {
	if s.Protected == "" {
		return "", nil
	}
	plain, err := storage.Unseal(s.Protected)
	if err != nil {
		return "", err
	}
	defer clear(plain)
	return string(plain), nil
}
