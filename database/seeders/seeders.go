package seeders

import (
	"context"

	laravel "go.laravel.com"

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

	for i := range 30 {
		author := users[i%len(users)]
		_, err := factories.Prompt.For("user", author).Create(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
