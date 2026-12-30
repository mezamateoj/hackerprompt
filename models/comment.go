package models

import "time"

type Comment struct {
	ID        int64      `json:"id"`
	PromptID  int64      `json:"prompt_id"`
	UserID    int64      `json:"user_id"`
	ParentID  *int64     `json:"parent_id"`
	Body      string     `json:"body"`
	Upvotes   int64      `json:"upvotes" db:",default"`
	Downvotes int64      `json:"downvotes" db:",default"`
	Score     int64      `json:"score" db:",default"`
	DeletedAt *time.Time `json:"deleted_at"`
	HiddenAt  *time.Time `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Prompt  *Prompt       `json:"prompt,omitzero" model:"belongs_to"`
	User    *User         `json:"user,omitzero" model:"belongs_to"`
	Parent  *Comment      `json:"-" model:"belongs_to,foreign_key=parent_id"`
	Replies []Comment     `json:"replies,omitzero" model:"has_many,foreign_key=parent_id"`
	Votes   []CommentVote `json:"-" model:"has_many"`
}
