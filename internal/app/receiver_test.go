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
		if result, ok := r.Accept(s.source, s.id, "OTP 1234", 60, now.Add(time.Duration(s.seconds)*time.Second)); (ok && !result.Repeated) != s.want {
			t.Error(s)
		}
	}
}
func TestAllForwardedText(t *testing.T) {
	p, _ := (verification.Rules{Exclude: "spam"}).Compile()
	r := Receiver{Parser: p}
	now := time.Now()
	for i, input := range []string{"  【示例】门口请扫码\n谢谢  ", "【示例】二维码已刷新", "【示例】验证码为 0123", "【示例】另一条验证码为 0123"} {
		v, ok := r.Accept("a", "", input, 60, now)
		if !ok || v.Body != input || v.Repeated != (i == 3) || (v.Code != "") != (i >= 2) {
			t.Fatalf("message %d not handled as expected", i)
		}
	}
	if _, ok := r.Accept("a", "", "spam 验证码 1234", 60, now); ok {
		t.Fatal("excluded message")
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
