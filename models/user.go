package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type User struct {
	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	Email           string     `json:"-"`
	EmailVerifiedAt *time.Time `json:"-"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	About           *string    `json:"about"`
	Karma           int64      `json:"karma" db:",default"`
	IsAdmin         bool       `json:"-" db:",default"`
	BannedAt        *time.Time `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Prompts      []Prompt      `json:"prompts,omitzero" model:"has_many"`
	Comments     []Comment     `json:"comments,omitzero" model:"has_many"`
	PromptVotes  []PromptVote  `json:"-" model:"has_many"`
	CommentVotes []CommentVote `json:"-" model:"has_many"`
	Flags        []Flag        `json:"-" model:"has_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) Creating(context.Context) error {
	u.Email = normalizeEmail(u.Email)
	return nil
}

func (u *User) Updating(_ context.Context, values db.Values) error {
	if email, ok := values["email"].(string); ok {
		values["email"] = normalizeEmail(email)
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
