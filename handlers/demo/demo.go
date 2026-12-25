// Package demo populates an empty database with sample household data.
package demo

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/forms"
	"app/service"
)

func Load(r *web.Request) *web.Response {
	if err := service.New().SeedDemo(r); err != nil {
		if errors.Is(err, service.ErrDemoExists) {
			inertia.Flash(r, "toast", "error.demoExists")
			return web.Back()
		}
		return forms.Fail(r, err)
	}
	inertia.Flash(r, "toast", "toast.demo")
	return web.Back()
}
