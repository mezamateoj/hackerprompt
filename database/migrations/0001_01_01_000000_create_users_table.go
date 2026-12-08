package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("username").Length(20)
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Text("about").Nullable()
		table.Integer("karma").Default(0)
		table.Boolean("is_admin").Default(false)
		table.Timestamp("banned_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("users_username_format_check", `username ~ '^[A-Za-z0-9_-]{2,20}$'`)
		table.Check("users_email_lowercase_check", "email = lower(email)")
	})
	if err != nil {
		return err
	}

	err = execAll(ctx,
		// "Mateo" and "mateo" are the same user; the name is shown as typed.
		`create unique index users_username_lower_unique on users (lower(username))`,
	)
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
