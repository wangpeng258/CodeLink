// Package verification is independent of transport, storage and clipboard access.
package verification

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Rules struct {
	Allow   string `json:"allow_senders,omitempty"`
	Aliases string `json:"aliases,omitempty"`
	Extract string `json:"extract,omitempty"`
	Require string `json:"require,omitempty"`
	Exclude string `json:"exclude,omitempty"`
}
type Parser struct {
	allow            map[string]bool
	aliases          map[string]string
	custom           []*regexp.Regexp
	require, exclude *regexp.Regexp
}
type Result struct {
	Sender, Code, Body string
	Repeated           bool
}

var (
	keyword      = regexp.MustCompile(`(?i)验证码|驗證碼|校验码|校驗碼|动态码|動態碼|短信码|簡訊碼|简讯码|登录码|登入碼|安全码|安全碼|\b(?:(?:verification|security|login|one[- ]time|confirmation|authentication)\s+code|otp|passcode|one[- ]time\s+password)\b`)
	digits       = regexp.MustCompile(`[0-9]+`)
	codeRE       = regexp.MustCompile(`^[0-9]{4,8}$`)
	prefix       = regexp.MustCompile(`^(?:【([^】]{1,32})】|\[([^\]]{1,32})\])`)
	amountBefore = regexp.MustCompile(`(?i)(?:[¥￥$€£]|金额|金額|尾号|尾號|订单号?|訂單號?|手机(?:号|号码)?|電話|卡号|账单|余额|支付|消费|交易|转账|客服|电话|order(?:\s*(?:id|no\.?|number))?|amount|price|phone|ending(?: in)?|USD|CNY)\s*(?:[:：#为是]\s*)?$`)
	amountAfter  = regexp.MustCompile(`(?i)^\s*(?:[元圆圓块塊年月日%％]|美元|人民币|USD\b|CNY\b|RMB\b|分钟|分鐘|秒|minutes?\b|seconds?\b)`)
)

func lines(v string) []string {
	var out []string
	for _, s := range strings.Split(v, "\n") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
func (r Rules) Compile() (*Parser, error) {
	p := &Parser{allow: map[string]bool{}, aliases: map[string]string{}}
	if len(r.Allow)+len(r.Aliases)+len(r.Extract)+len(r.Require)+len(r.Exclude) > 16384 {
		return nil, errors.New("rule_invalid")
	}
	for _, name := range lines(strings.ReplaceAll(r.Allow, ",", "\n")) {
		p.allow[strings.ToLower(name)] = true
	}
	for _, row := range lines(r.Aliases) {
		src, name, ok := strings.Cut(row, "=")
		src = strings.TrimSpace(src)
		name = strings.TrimSpace(name)
		if !ok || src == "" || name == "" || safeSender(name) == "" {
			return nil, errors.New("alias_invalid")
		}
		p.aliases[strings.ToLower(src)] = name
	}
	for _, row := range lines(r.Extract) {
		re, err := regexp.Compile(row)
		if err != nil || re.NumSubexp() != 1 || len(p.custom) >= 16 {
			return nil, errors.New("rule_invalid")
		}
		p.custom = append(p.custom, re)
	}
	var err error
	if r.Require != "" {
		p.require, err = regexp.Compile(r.Require)
		if err != nil {
			return nil, errors.New("filter_invalid")
		}
	}
	if r.Exclude != "" {
		p.exclude, err = regexp.Compile(r.Exclude)
		if err != nil {
			return nil, errors.New("filter_invalid")
		}
	}
	return p, nil
}

// Only accept a short source label, never copy SMS text into the sender field.
func safeSender(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 48 || keyword.MatchString(s) {
		return ""
	}
	for _, c := range s {
		if !(unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune(" -_+().&@·", c)) {
			return ""
		}
	}
	return s
}
func (p *Parser) Parse(message string) (Result, bool) {
	result, accepted := p.Message(message)
	return result, accepted && result.Code != ""
}

// Message returns an accepted SMS even when it has no code. Keep the exact
// original separate from the normalized text used for recognition.
func (p *Parser) Message(message string) (Result, bool) {
	original := message
	body := strings.TrimSpace(message)
	sender := ""
	if strings.HasPrefix(body, "{") || strings.HasPrefix(body, "[\"") {
		var sms struct{ Type, Sender, Content string }
		if json.Unmarshal([]byte(body), &sms) != nil || !strings.EqualFold(sms.Type, "sms") {
			return Result{}, false
		}
		original = sms.Content
		body = strings.TrimSpace(original)
		sender = safeSender(sms.Sender)
	}
	if body == "" || strings.ContainsRune(original, '\x00') {
		return Result{}, false
	}
	if sender == "" {
		if m := prefix.FindStringSubmatch(body); m != nil {
			sender = safeSender(m[1] + m[2])
			if sender != "" {
				body = strings.TrimSpace(body[len(m[0]):])
			}
		}
	}
	key := strings.ToLower(sender)
	if len(p.allow) > 0 && !p.allow[key] || p.require != nil && !p.require.MatchString(body) || p.exclude != nil && p.exclude.MatchString(body) {
		return Result{}, false
	}
	if alias, ok := p.aliases[key]; ok {
		sender = alias
	}
	for _, r := range p.custom {
		if idx := r.FindStringSubmatchIndex(body); len(idx) == 4 && idx[2] >= 0 {
			a, b := idx[2], idx[3]
			if codeRE.MatchString(body[a:b]) && bounded(body, a, b) {
				return Result{Sender: sender, Code: body[a:b], Body: original}, true
			}
		}
	}
	return Result{Sender: sender, Code: extract(body), Body: original}, true
}
func digit(c byte) bool { return c >= '0' && c <= '9' }
func bounded(s string, a, b int) bool {
	return (a == 0 || !digit(s[a-1])) && (b == len(s) || !digit(s[b]))
}
func adjacent(s string, a, b int) bool {
	// Reject digit groups in phone numbers, dates, prices and tracking IDs.
	before, after := s[:a], s[b:]
	if len(before) >= 2 && strings.ContainsAny(before[len(before)-1:], ".,/-") && digit(before[len(before)-2]) {
		return true
	}
	if len(after) >= 2 && strings.ContainsAny(after[:1], ".,/-") && digit(after[1]) {
		return true
	}
	return amountBefore.MatchString(before) || amountAfter.MatchString(after)
}
func extract(s string) string {
	keys := keyword.FindAllStringIndex(s, 64)
	if len(keys) == 0 {
		return ""
	}
	best, score := "", 100
	for _, num := range digits.FindAllStringIndex(s, 128) {
		a, b := num[0], num[1]
		if b-a < 4 || b-a > 8 || adjacent(s, a, b) {
			continue
		}
		for _, k := range keys {
			start, end, penalty := k[1], a, 0
			if b <= k[0] {
				start, end, penalty = b, k[0], 1
			}
			if start > end || end-start > 96 {
				continue
			}
			gap := s[start:end]
			if strings.ContainsAny(strings.Trim(gap, " \r\n\t：:"), "。;；!?！？\n") || digits.MatchString(gap) {
				continue
			}
			d := utf8.RuneCountInString(gap)
			if d <= 24 && 2*d+penalty < score {
				best, score = s[a:b], 2*d+penalty
			}
		}
	}
	return best
}
