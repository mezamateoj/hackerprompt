package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

type Prompt struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	Title         string     `json:"title"`
	Slug          string     `json:"slug"`
	Body          string     `json:"body"`
	Description   *string    `json:"description"`
	ExampleOutput *string    `json:"example_output"`
	BodyHash      string     `json:"-"`
	Upvotes       int64      `json:"upvotes" db:",default"`
	Downvotes     int64      `json:"downvotes" db:",default"`
	Score         int64      `json:"score" db:",default"`
	CommentCount  int64      `json:"comment_count" db:",default"`
	HotRank       float64    `json:"-" db:",default"`
	DeletedAt     *time.Time `json:"deleted_at"`
	HiddenAt      *time.Time `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	User     *User        `json:"user,omitzero" model:"belongs_to"`
	Comments []Comment    `json:"comments,omitzero" model:"has_many"`
	Votes    []PromptVote `json:"-" model:"has_many"`
	Tags     []Tag        `json:"tags,omitzero" model:"belongs_to_many"`
}

func (p *Prompt) Creating(context.Context) error {
	p.Slug = PromptSlug(p.Title)
	p.BodyHash = PromptBodyHash(p.Body)
	return nil
}

func (p *Prompt) Updating(_ context.Context, values db.Values) error {
	if title, ok := values["title"].(string); ok {
		values["slug"] = PromptSlug(title)
	}
	if body, ok := values["body"].(string); ok {
		values["body_hash"] = PromptBodyHash(body)
	}
	return nil
}

// PromptSlug is the cosmetic part of /p/{id}/{slug}. It isn't unique.
func PromptSlug(title string) string {
	slug := str.Slug(title)
	if len(slug) > 80 {
		slug = strings.TrimRight(slug[:80], "-")
	}
	if slug == "" {
		return "prompt"
	}
	return slug
}

// PromptBodyHash identifies duplicate prompts: case and whitespace
// differences don't make a prompt new.
func PromptBodyHash(body string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(body), " "))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}
