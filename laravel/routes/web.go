// Package routes maps URLs to handlers.
package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/members"
	"app/handlers/preferences"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/members")
	route.Get("/members", members.Index)
	route.Post("/members", members.Store)
	route.Put("/members/{member}", members.Update)
	route.Delete("/members/{member}", members.Destroy)
	route.Put("/preferences", preferences.Update)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
