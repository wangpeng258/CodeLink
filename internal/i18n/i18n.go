package i18n

import (
	"embed"
	"encoding/json"
)

//go:embed locales/*.json
var files embed.FS
var Languages = []string{"zh-CN", "en-US", "zh-TW"}
var Names = []string{"简体中文", "English", "繁體中文"}

type Text map[string]string

func Load(language string) Text {
	b, err := files.ReadFile("locales/" + language + ".json")
	if err != nil {
		panic(err)
	}
	var m Text
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return m
}
