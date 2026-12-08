package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Comment makes a top-level comment on a new prompt, by a new user.
var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Paragraph()}
}).For("prompt", Prompt).For("user", User)

// ReplyTo makes the comment a reply to parent, on parent's prompt.
func ReplyTo(parent models.Comment) func(*factory.Faker, *models.Comment) {
	return func(_ *factory.Faker, comment *models.Comment) {
		comment.ParentID = &parent.ID
		comment.PromptID = parent.PromptID
	}
}
