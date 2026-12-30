package models

import "time"

type FlagReason string

// The database's flags_reason_check accepts only these.
const (
	FlagSpam      FlagReason = "spam"
	FlagOffensive FlagReason = "offensive"
	FlagDuplicate FlagReason = "duplicate"
	FlagOther     FlagReason = "other"
)

// Flag reports exactly one prompt or one comment.
type Flag struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	PromptID   *int64     `json:"prompt_id"`
	CommentID  *int64     `json:"comment_id"`
	Reason     FlagReason `json:"reason"`
	Note       *string    `json:"note"`
	ResolvedAt *time.Time `json:"resolved_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User    *User    `json:"-" model:"belongs_to"`
	Prompt  *Prompt  `json:"-" model:"belongs_to"`
	Comment *Comment `json:"-" model:"belongs_to"`
}
