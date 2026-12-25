package preferences

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/service"
)

type Settings struct {
	ForecastMonths int  `json:"forecast_months"`
	Effects        bool `json:"effects"`
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ForecastMonths, rule.Required))
}

func Save(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}
	err = service.New().SaveSettings(r, service.Settings{ForecastMonths: form.ForecastMonths, Effects: form.Effects})
	var invalid *service.Invalid
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, lang.Get(r, "field."+invalid.Field)+": "+lang.Get(r, invalid.Code))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "toast.saved")
	return web.Back()
}
