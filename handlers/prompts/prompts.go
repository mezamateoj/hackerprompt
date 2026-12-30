package prompts

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

const PerPage = 30

// hotRank is the Hacker News formula: score decays with age in hours.
// created_at is stored in UTC, so compare against UTC now.
const hotRank = `(score + 1) / power(extract(epoch from (now() at time zone 'utc') - created_at) / 3600 + 2, 1.8) desc`

type Author struct {
	Username string `json:"username"`
}

type Tag struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// Summary is a prompt as a feed row: no body, so lists stay small.
type Summary struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Slug         string    `json:"slug"`
	Score        int64     `json:"score"`
	CommentCount int64     `json:"commentCount"`
	CreatedAt    time.Time `json:"createdAt"`
	Author       Author    `json:"author"`
	Tags         []Tag     `json:"tags"`
}

// Live is every prompt a visitor may see: not deleted, not hidden.
func Live() *model.Builder[models.Prompt] {
	return model.Query[models.Prompt]().WhereNull("deleted_at").WhereNull("hidden_at")
}

// Feed renders a page of prompts in the order query gives them.
func Feed(r *web.Request, query *model.Builder[models.Prompt], title string) *web.Response {
	page, err := query.With("user", "tags").Paginate(r, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: title})

	return inertia.Render("Prompts/Index", inertia.Props{
		"title":   title,
		"prompts": page.OnEachSide(1).Map(summarize),
	})
}

func Index(r *web.Request) *web.Response {
	return Feed(r, Live().OrderByRaw(hotRank).OrderByDesc("id"), "Top")
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("prompt")
	if err != nil {
		return web.Fail(err)
	}

	prompt, err := Live().With("user", "tags").Find(r, id)
	if err != nil {
		return web.Fail(err)
	}

	// One URL per prompt: fix a missing or outdated slug with a permanent redirect.
	if r.PathValue("slug") != prompt.Slug {
		return web.Redirect(URL(prompt)).WithStatus(http.StatusMovedPermanently)
	}

	description := str.Limit(prompt.Body, 160)
	if prompt.Description != nil {
		description = str.Limit(*prompt.Description, 160)
	}
	head.Merge(r, head.Head{Title: prompt.Title, Description: description, Type: "article"})

	return inertia.Render("Prompts/Show", inertia.Props{
		"prompt": Detail{
			Summary:       summarize(prompt),
			Body:          prompt.Body,
			Description:   prompt.Description,
			ExampleOutput: prompt.ExampleOutput,
		},
	})
}

// Detail is a prompt as its own page shows it. Nil pointers encode as null.
type Detail struct {
	Summary       `tstype:",extends"`
	Body          string  `json:"body"`
	Description   *string `json:"description" tstype:"string | null,required"`
	ExampleOutput *string `json:"exampleOutput" tstype:"string | null,required"`
}

func URL(prompt models.Prompt) string {
	return fmt.Sprintf("/p/%d/%s", prompt.ID, prompt.Slug)
}

func summarize(prompt models.Prompt) Summary {
	summary := Summary{
		ID:           prompt.ID,
		Title:        prompt.Title,
		Slug:         prompt.Slug,
		Score:        prompt.Score,
		CommentCount: prompt.CommentCount,
		CreatedAt:    prompt.CreatedAt,
		Tags:         []Tag{},
	}
	if prompt.User != nil {
		summary.Author = Author{Username: prompt.User.Username}
	}
	for _, tag := range prompt.Tags {
		summary.Tags = append(summary.Tags, Tag{Name: tag.Name, Slug: tag.Slug})
	}
	return summary
}
