package middleware

import (
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"
)

// Locales and Themes are the accepted values, default first.
var (
	Locales = []string{"he", "en"}
	Themes  = []string{"auto", "light", "dark"}
)

// Preference reads a cookie, falling back to the first accepted value.
func Preference(r *web.Request, name string, accepted []string) string {
	if c, err := r.Cookie(name); err == nil {
		for _, v := range accepted {
			if v == c.Value {
				return v
			}
		}
	}
	return accepted[0]
}

// Locale sets the request's language. It runs before Inertia, which shares translations.
func Locale(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(lang.WithLocale(r, Preference(r, "lang", Locales))))
}

// RootView passes language and theme to the HTML document. It runs after Inertia.
func RootView(r *web.Request, next web.Next) *web.Response {
	locale, dir := lang.Locale(r), "ltr"
	if locale == "he" {
		dir = "rtl"
	}
	inertia.ViewData(r, "lang", locale)
	inertia.ViewData(r, "dir", dir)
	inertia.ViewData(r, "theme", Preference(r, "theme", Themes))
	return next(r)
}
