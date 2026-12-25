// Package routes maps URLs to handlers.
package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/demo"
	"app/handlers/forms"
	"app/handlers/pages"
	"app/handlers/preferences"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", pages.Month)
	route.Get("/year", pages.Year)
	route.Get("/forecast", pages.Forecast)
	route.Get("/recurring", pages.Recurring)
	route.Get("/settings", pages.Settings)
	route.Get("/networth", pages.NetWorth)
	route.Get("/networth/assets", pages.Assets)
	route.Get("/networth/holdings", pages.Holdings)
	route.Get("/networth/goal", forms.Goal)
	route.Put("/networth/goal", forms.SaveGoal)
	route.Get("/networth/values", forms.Values)
	route.Put("/networth/values", forms.SaveValues)
	route.Get("/form/{resource}", forms.Show)
	route.Post("/form/{resource}", forms.Store)
	route.Put("/form/{resource}/{id}", forms.Update)
	route.Delete("/form/{resource}/{id}", forms.Destroy)
	route.Post("/confirm/{id}", forms.Confirm)
	route.Put("/settings", preferences.Save)
	route.Put("/preferences", preferences.Update)
	route.Post("/demo", demo.Load)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
