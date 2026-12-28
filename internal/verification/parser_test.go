package verification

import "testing"

func TestSMSOriginal(t *testing.T) {
	p, _ := (Rules{}).Compile()
	body := "  【银行】您的验证码是 0026。\n请勿转发。\t"
	for _, s := range []string{body, `{"type":"sms","content":"  【银行】您的验证码是 0026。\n请勿转发。\t"}`} {
		got, ok := p.Message(s)
		if !ok || got.Body != body || got.Code != "0026" || got.Sender != "银行" {
			t.Fatal("prefix, whitespace or code lost")
		}
	}
	for _, raw := range []string{"  ", `{"type":"mail","content":"含码"}`, `{"type":"sms","content":123}`, `{"type":"sms","content":""}`} {
		if _, ok := p.Message(raw); ok {
			t.Error("invalid message accepted")
		}
	}
}

func TestParse(t *testing.T) {
	p, _ := (Rules{}).Compile()
	for _, tc := range []struct{ message, code, sender string }{
		{"您的验证码是 583921，请勿泄露。", "583921", ""},
		{"Apple 验证码：583921", "583921", ""},
		{"登录验证码：\n012345\n有效期 10 分钟。", "012345", ""},
		{"Your verification code is 003921.", "003921", ""},
		{"登录验证码 829315，有效期 5 分钟。", "829315", ""},
		{"【银行】尾号 6666，支出 1000.00 元，动态码 1080", "1080", "银行"},
		{"[Acme] 12003456 is your one-time password", "12003456", "Acme"},
		{`{"type":"sms","sender":"Apple","content":"安全码：321000","timestamp":1}`, "321000", "Apple"},
		{"手机 13900000000，验证码 1234", "1234", ""},
		{"验证码 123456789", "", ""}, {"验证码 1000 元", "", ""}, {"金额￥5800.25，验证码已失效", "", ""},
		{"订单号 123456，未获取验证码", "", ""}, {"您的 OTP 已过期，联系 400-888-8888", "", ""},
		{"收到 999999", "", ""}, {"583921", "", ""}, {"OTP: 12", "", ""},
		{`{"type":"email","content":"OTP 974522"}`, "", ""}, {`{"type":"sms","content":"OTP: 5555"`, "", ""},
		{"安全碼 5533", "5533", ""}, {"Your passcode is 0070.", "0070", ""},
	} {
		got, ok := p.Parse(tc.message)
		if ok != (tc.code != "") || got.Code != tc.code || ok && got.Sender != tc.sender {
			t.Errorf("%q: result %#v ok=%t", tc.message, got, ok)
		}
	}
}
func TestRules(t *testing.T) {
	r := Rules{Allow: "bank, Acme", Aliases: "Bank=My bank", Extract: `PIN: ([0-9]{4})`, Require: "sign in", Exclude: "spam"}
	p, err := r.Compile()
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := p.Parse("[Bank] sign in PIN: 0123"); !ok || v.Code != "0123" || v.Sender != "My bank" {
		t.Fatal(v)
	}
	for _, s := range []string{"[Unknown] sign in PIN: 1111", "[Bank] PIN: 1212", "[bank] sign in PIN: 91234", "[bank] sign in OTP: 1234 spam"} {
		if _, ok := p.Parse(s); ok {
			t.Error(s)
		}
	}
	for _, r := range []Rules{{Extract: "no group"}, {Extract: "(bad"}, {Aliases: "missing"}, {Require: "("}, {Exclude: "**"}} {
		if _, err := r.Compile(); err == nil {
			t.Fatal("invalid rule")
		}
	}
}
