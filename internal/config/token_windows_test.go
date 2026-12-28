package config

import "testing"

func TestProtect(t *testing.T) {
	value, err := Protect("test-value")
	if err != nil {
		t.Fatal(err)
	}
	if value == "test-value" {
		t.Fatal("plaintext")
	}
	token, err := (Source{Protected: value}).Token()
	if err != nil || token != "test-value" {
		t.Fatal("DPAPI round trip failed", err)
	}
}
