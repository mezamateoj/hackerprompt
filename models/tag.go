package models

import (
	"context"
	"time"

	"go.laravel.com/str"
)

type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Prompts []Prompt `json:"prompts,omitzero" model:"belongs_to_many"`
}

func (t *Tag) Creating(context.Context) error {
	if t.Slug == "" {
		t.Slug = str.Slug(str.ASCII(t.Name))
	}
	return nil
}
