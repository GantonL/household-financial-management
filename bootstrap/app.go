// Package bootstrap describes the application.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/handlers/api"
	translations "app/lang"
	"app/middleware"
	"app/resources"
	"app/routes"
	"app/service"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: routes.Web, API: routes.API, Health: "/up"},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Append(web.MiddlewareFunc(middleware.LocalOnly))
			m.Global.Append(web.MiddlewareFunc(api.JSONBody))
			m.Web.Append(web.MiddlewareFunc(middleware.Locale))
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
			m.Web.Append(web.MiddlewareFunc(middleware.RootView))
		},
		Views:        resources.Views,
		Translations: translations.Files,
		Drivers:      []db.Driver{sqlite.Driver},
		Migrations:   migrations.All,
		Commands:     commands.All,
	}
}

func share(r *web.Request) (inertia.Props, error) {
	locale := lang.Locale(r)
	messages, err := translations.Messages(locale)
	if err != nil {
		return nil, err
	}
	settings, err := service.New().Settings(r)
	quote := service.LiveRates(r)
	return inertia.Props{
		"effects":   settings.Effects,
		"t":         messages,
		"lang":      locale,
		"theme":     middleware.Preference(r, "theme", middleware.Themes),
		"ratesLive": quote.Live,
		"rates":     quote.Display(),
	}, err
}
