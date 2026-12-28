package app

import (
	"crypto/sha256"
	"strings"
	"time"

	"github.com/wangpeng258/CodeLink/internal/verification"
)

// Receiver runs on the window thread. Bound both caches even for a busy topic.
// IDs are scoped to an endpoint. Duplicate codes may arrive via different topics.
type Receiver struct {
	Parser *verification.Parser
	ids    map[[32]byte]time.Time
	codes  map[[32]byte]time.Time
}

func (r *Receiver) Accept(source, id, body string, window int, now time.Time) (verification.Result, bool) {
	result, ok := r.Parser.Message(body)
	if !ok {
		return result, false
	}
	if id != "" && seen(&r.ids, source+"\x00"+id, now, 10*time.Minute) {
		return verification.Result{}, false
	}
	// Distinct messages may contain the same code. Suppress extra clipboard
	// writes and alerts, but don't lose the second message's original text.
	if result.Code != "" && window > 0 {
		result.Repeated = seen(&r.codes, strings.ToLower(result.Sender)+"\x00"+result.Code, now, time.Duration(window)*time.Second)
	}
	return result, true
}
func seen(cache *map[[32]byte]time.Time, key string, now time.Time, ttl time.Duration) bool {
	if *cache == nil {
		*cache = make(map[[32]byte]time.Time)
	}
	items := *cache
	k := sha256.Sum256([]byte(key))
	if t, ok := items[k]; ok && now.Sub(t) < ttl {
		return true
	}
	if len(items) >= 512 {
		var oldest [32]byte
		var first time.Time
		for h, t := range items {
			if now.Sub(t) >= ttl {
				delete(items, h)
			} else if first.IsZero() || t.Before(first) {
				first = t
				oldest = h
			}
		}
		if len(items) >= 512 {
			delete(items, oldest)
		}
	}
	items[k] = now
	return false
}
