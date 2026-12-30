package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database fills a local database with something to look at. Votes are left
// out until the vote action exists, so the stored counters stay correct.
func database(ctx context.Context) error {
	tester, err := factories.User.Create(ctx, func(user *models.User) {
		user.Username = "tester"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	users, err := factories.User.CreateMany(ctx, 10)
	if err != nil {
		return err
	}
	users = append(users, tester)

	var tags []models.Tag
	for _, name := range []string{"Claude", "GPT", "Coding", "Writing", "Agents"} {
		tag := models.Tag{Name: name}
		if err := model.Create(ctx, &tag); err != nil {
			return err
		}
		tags = append(tags, tag)
	}

	for i := range 30 {
		author := users[i%len(users)]
		prompt, err := factories.Prompt.For("user", author).Create(ctx)
		if err != nil {
			return err
		}
		if err := model.Attach(ctx, &prompt, "tags", tags[i%len(tags)]); err != nil {
			return err
		}
	}

	return nil
}
