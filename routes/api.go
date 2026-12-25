package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/api"
)

func API(route *routing.Router, _ *config.Config) { api.Routes(route) }
