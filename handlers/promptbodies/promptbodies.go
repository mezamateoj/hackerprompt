package promptbodies

import (
	"go.laravel.com/web"

	"app/handlers/prompts"
)

// Body is what the feed's copy button puts on the clipboard.
type Body struct {
	Body string `json:"body"`
}

// Show returns a live prompt's text, so a feed row can copy it without
// sending every body with the feed.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("prompt")
	if err != nil {
		return web.Fail(err)
	}

	prompt, err := prompts.Live().Find(r, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Body{Body: prompt.Body})
}
