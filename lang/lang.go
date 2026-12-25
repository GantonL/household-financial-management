// Package lang embeds the translations, which the server and the pages share.
package lang

import (
	"embed"
	"encoding/json"
)

//go:embed *.json
var Files embed.FS

// Messages returns the whole dictionary of a locale.
func Messages(locale string) (map[string]any, error) {
	raw, err := Files.ReadFile(locale + ".json")
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	return out, json.Unmarshal(raw, &out)
}
