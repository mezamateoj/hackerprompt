package newest

import (
	"go.laravel.com/web"

	"app/handlers/prompts"
)

func Index(r *web.Request) *web.Response {
	return prompts.Feed(r, prompts.Live().OrderByDesc("created_at").OrderByDesc("id"), "New")
}
