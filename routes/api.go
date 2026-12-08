package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/health"
	"app/handlers/ping"
	"app/handlers/promptbodies"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/ping", ping.Show)
	route.Get("/health", health.Show)
	route.Get("/version", version)

	route.Get("/prompts/{prompt}/body", promptbodies.Show).Where("prompt", routing.Number)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
