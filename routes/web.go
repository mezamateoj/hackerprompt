package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/newest"
	"app/handlers/prompts"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", prompts.Index).Name("home")
	route.Get("/new", newest.Index).Name("newest")
	route.Get("/p/{prompt}/{slug?}", prompts.Show).Where("prompt", routing.Number).Name("prompts.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
