package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		// Alphanumeric always passes users_username_format_check.
		Username:        "u" + fake.Unique().Alphanumeric(12),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Admin(_ *factory.Faker, user *models.User) {
	user.IsAdmin = true
}

func Username(username string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.Username = username
	}
}
