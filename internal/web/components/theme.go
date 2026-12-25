package components

import (
	"context"

	"household-financial-management/internal/i18n"
)

type Theme string

const (
	ThemeAuto  Theme = "auto"
	ThemeLight Theme = "light"
	ThemeDark  Theme = "dark"
)

func ParseTheme(s string) Theme {
	switch t := Theme(s); t {
	case ThemeLight, ThemeDark:
		return t
	}
	return ThemeAuto
}

type themeKey struct{}

func WithTheme(ctx context.Context, t Theme) context.Context {
	return context.WithValue(ctx, themeKey{}, t)
}

func themeFrom(ctx context.Context) Theme {
	if t, ok := ctx.Value(themeKey{}).(Theme); ok {
		return t
	}
	return ThemeAuto
}

func otherLang(ctx context.Context) string {
	if i18n.From(ctx) == i18n.Hebrew {
		return string(i18n.English)
	}
	return string(i18n.Hebrew)
}
