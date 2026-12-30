package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Flag makes a spam report on a new prompt.
var Flag = factory.New(func(*factory.Faker) models.Flag {
	return models.Flag{Reason: models.FlagSpam}
}).For("user", User).For("prompt", Prompt)
