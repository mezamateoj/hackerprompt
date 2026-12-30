package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPromptTagTable(ctx context.Context) error {
	return schema.Create(ctx, "prompt_tag", func(table *schema.Blueprint) {
		table.ForeignID("prompt_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Primary("prompt_id", "tag_id")
		table.Index("tag_id", "prompt_id")
	})
}
