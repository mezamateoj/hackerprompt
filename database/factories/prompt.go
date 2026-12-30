package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Prompt makes a live prompt with an author of its own.
var Prompt = factory.New(func(fake *factory.Faker) models.Prompt {
	return models.Prompt{
		Title:       fake.Sentence(),
		Body:        fake.Paragraphs(3) + "\n\n" + fake.Unique().Alphanumeric(16),
		Description: new(fake.Sentence()),
	}
}).For("user", User)

func PromptBody(body string) func(*factory.Faker, *models.Prompt) {
	return func(_ *factory.Faker, prompt *models.Prompt) {
		prompt.Body = body
	}
}

func DeletedPrompt(fake *factory.Faker, prompt *models.Prompt) {
	prompt.DeletedAt = new(fake.Now())
}

func HiddenPrompt(fake *factory.Faker, prompt *models.Prompt) {
	prompt.HiddenAt = new(fake.Now())
}
