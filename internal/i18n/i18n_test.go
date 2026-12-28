package i18n

import "testing"

func TestLocales(t *testing.T) {
	base := Load("zh-CN")
	for _, l := range Languages {
		text := Load(l)
		if len(base) != len(text) {
			t.Fatal(l)
		}
		for key := range base {
			if text[key] == "" {
				t.Error(l, key)
			}
		}
	}
}
