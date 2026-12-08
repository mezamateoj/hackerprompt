package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/health"
	"app/handlers/ping"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/ping", ping.Show)
	route.Get("/health", health.Show)
	route.Get("/version", version)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
