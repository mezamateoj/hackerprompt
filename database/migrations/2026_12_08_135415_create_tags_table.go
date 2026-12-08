package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTable(ctx context.Context) error {
	return schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(40)
		table.String("slug").Length(40).Unique()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("tags_slug_format_check", `slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'`)
	})
}
