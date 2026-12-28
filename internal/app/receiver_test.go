package app

import (
	"github.com/wangpeng258/CodeLink/internal/verification"
	"testing"
	"time"
)

func TestDedupe(t *testing.T) {
	p, _ := (verification.Rules{}).Compile()
	r := Receiver{Parser: p}
	now := time.Now()
	for _, s := range []struct {
		source, id string
		seconds    int
		want       bool
	}{{"a", "x", 0, true}, {"a", "x", 80, false}, {"b", "x", 20, false}, {"a", "y", 61, true}} {
		if _, ok := r.Accept(s.source, s.id, "OTP 1234", 60, now.Add(time.Duration(s.seconds)*time.Second)); ok != s.want {
			t.Error(s)
		}
	}
}
func TestNewer(t *testing.T) {
	if v, e := newer("v1.10.0", "1.2.0"); v == "" || e != nil {
		t.Error("numeric comparison")
	}
	if v, _ := newer("v1.2.0", "1.2.1"); v != "" {
		t.Error("older")
	}
	if _, e := newer("v2.0.1;start", "1.2.0"); e == nil {
		t.Error("invalid tag")
	}
}
