// Package i18n resolves UI strings for the request language.
package i18n

import (
	"context"
	"embed"
	"encoding/json"
)

//go:embed *.json
var files embed.FS

type Lang string

const (
	Hebrew  Lang = "he"
	English Lang = "en"
)

var catalogs = map[Lang]map[string]string{Hebrew: load(Hebrew), English: load(English)}

func load(l Lang) map[string]string {
	raw, err := files.ReadFile(string(l) + ".json")
	if err != nil {
		panic(err)
	}
	m := map[string]string{}
	if err := json.Unmarshal(raw, &m); err != nil {
		panic(err)
	}
	return m
}

// Parse returns the language for s, defaulting to Hebrew.
func Parse(s string) Lang {
	if _, ok := catalogs[Lang(s)]; ok {
		return Lang(s)
	}
	return Hebrew
}

func (l Lang) Dir() string {
	if l == Hebrew {
		return "rtl"
	}
	return "ltr"
}

type key struct{}

func With(ctx context.Context, l Lang) context.Context { return context.WithValue(ctx, key{}, l) }

func From(ctx context.Context) Lang {
	if l, ok := ctx.Value(key{}).(Lang); ok {
		return l
	}
	return Hebrew
}

// T translates k, returning k itself when missing so gaps are visible.
func T(ctx context.Context, k string) string {
	if s, ok := catalogs[From(ctx)][k]; ok {
		return s
	}
	return k
}
