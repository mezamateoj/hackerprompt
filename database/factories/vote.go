package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var PromptVote = factory.New(func(*factory.Faker) models.PromptVote {
	return models.PromptVote{Value: models.Upvote}
}).For("user", User).For("prompt", Prompt)

var CommentVote = factory.New(func(*factory.Faker) models.CommentVote {
	return models.CommentVote{Value: models.Upvote}
}).For("user", User).For("comment", Comment)

func DownPromptVote(_ *factory.Faker, vote *models.PromptVote) {
	vote.Value = models.Downvote
}

func DownCommentVote(_ *factory.Faker, vote *models.CommentVote) {
	vote.Value = models.Downvote
}
