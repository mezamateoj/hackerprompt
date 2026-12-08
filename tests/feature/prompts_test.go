package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"app/database/factories"
	"app/handlers/prompts"
	"app/models"
	"app/tests"
)

func TestTheFrontPageListsLivePrompts(t *testing.T) {
	client := tests.New(t)
	live := client.Create(factories.Prompt, func(p *models.Prompt) { p.Title = "Live prompt" })
	client.Create(factories.Prompt.State(factories.DeletedPrompt))
	client.Create(factories.Prompt.State(factories.HiddenPrompt))

	client.Get("/").
		AssertOK().
		AssertInertia("Prompts/Index").
		AssertProp("prompts.total", 1).
		AssertProp("prompts.data.0.id", live.ID).
		AssertProp("prompts.data.0.title", "Live prompt").
		AssertProp("prompts.data.0.author.username", live.User.Username).
		AssertPropMissing("prompts.data.0.body").
		AssertTitle("Top · HackerPrompt")
}

func TestTheFrontPageRanksByScoreDecayingWithAge(t *testing.T) {
	client := tests.New(t)
	now := time.Now().UTC()
	// Popular but two days old, versus a little less popular from an hour ago.
	old := client.Create(factories.Prompt, func(p *models.Prompt) {
		p.Upvotes, p.Score, p.CreatedAt = 50, 50, now.Add(-48*time.Hour)
	})
	fresh := client.Create(factories.Prompt, func(p *models.Prompt) {
		p.Upvotes, p.Score, p.CreatedAt = 10, 10, now.Add(-time.Hour)
	})

	client.Get("/").
		AssertOK().
		AssertProp("prompts.data.0.id", fresh.ID).
		AssertProp("prompts.data.1.id", old.ID)
}

func TestNewListsTheMostRecentFirst(t *testing.T) {
	client := tests.New(t)
	now := time.Now().UTC()
	older := client.Create(factories.Prompt, func(p *models.Prompt) {
		p.Upvotes, p.Score, p.CreatedAt = 100, 100, now.Add(-time.Hour)
	})
	newer := client.Create(factories.Prompt, func(p *models.Prompt) { p.CreatedAt = now })

	client.Get("/new").
		AssertOK().
		AssertInertia("Prompts/Index").
		AssertProp("title", "New").
		AssertProp("prompts.data.0.id", newer.ID).
		AssertProp("prompts.data.1.id", older.ID)
}

func TestFeedsArePaginated(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(prompts.PerPage+1, factories.Prompt)

	page := client.Get("/new?page=2").
		AssertOK().
		AssertProp("prompts.current_page", 2).
		AssertProp("prompts.from", prompts.PerPage+1)

	if rows := page.Prop[[]prompts.Summary]("prompts.data"); len(rows) != 1 {
		t.Fatalf("page 2 has %d prompts, want 1", len(rows))
	}
}

func TestThePromptPageShowsThePrompt(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt, func(p *models.Prompt) {
		p.Title = "Refactor this function"
		p.Body = "You are a senior engineer. Refactor..."
	})

	client.Get(prompts.URL(prompt)).
		AssertOK().
		AssertInertia("Prompts/Show").
		AssertProp("prompt.id", prompt.ID).
		AssertProp("prompt.body", "You are a senior engineer. Refactor...").
		AssertProp("prompt.author.username", prompt.User.Username).
		AssertPropMissing("prompt.bodyHash").
		AssertTitle("Refactor this function · HackerPrompt")
}

func TestThePromptPageRedirectsToItsCanonicalSlug(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt, func(p *models.Prompt) { p.Title = "Canonical title" })

	for _, path := range []string{
		fmt.Sprintf("/p/%d", prompt.ID),
		fmt.Sprintf("/p/%d/old-title", prompt.ID),
	} {
		client.WithoutRedirects().Get(path).
			AssertStatus(http.StatusMovedPermanently).
			AssertHeader("Location", fmt.Sprintf("/p/%d/canonical-title", prompt.ID))
	}
}

func TestHiddenDeletedAndMissingPromptsAreNotFound(t *testing.T) {
	client := tests.New(t)
	deleted := client.Create(factories.Prompt.State(factories.DeletedPrompt))
	hidden := client.Create(factories.Prompt.State(factories.HiddenPrompt))

	client.Get(prompts.URL(deleted)).AssertNotFound()
	client.Get(prompts.URL(hidden)).AssertNotFound()
	client.Get("/p/999999999/nope").AssertNotFound()
	client.Get("/p/abc/nope").AssertNotFound()
}
