// Package preferences stores the visitor's language and theme.
package preferences

import (
	"go.laravel.com/cookie"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/middleware"
)

type Form struct {
	Lang  string `json:"lang"`
	Theme string `json:"theme"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Lang, rule.In(middleware.Locales...)),
		rule.Field(&f.Theme, rule.In(middleware.Themes...)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	res := web.Back()
	for name, value := range map[string]string{"lang": form.Lang, "theme": form.Theme} {
		if value != "" {
			res = res.WithCookie(cookie.Forever(name, value))
		}
	}
	return res
}
