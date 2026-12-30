package migrations

import (
	"context"

	"go.laravel.com/db"
)

// execAll runs Postgres-only statements the schema builder can't express,
// such as partial and expression indexes, inside the migration's transaction.
func execAll(ctx context.Context, statements ...string) error {
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
