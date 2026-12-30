package models

import "time"

// Vote values. The database only accepts these two.
const (
	Upvote   int16 = 1
	Downvote int16 = -1
)

type PromptVote struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PromptID  int64     `json:"prompt_id"`
	Value     int16     `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User   *User   `json:"-" model:"belongs_to"`
	Prompt *Prompt `json:"-" model:"belongs_to"`
}

type CommentVote struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	CommentID int64     `json:"comment_id"`
	Value     int16     `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    *User    `json:"-" model:"belongs_to"`
	Comment *Comment `json:"-" model:"belongs_to"`
}
