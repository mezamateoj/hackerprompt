package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentVotesTable(ctx context.Context) error {
	return schema.Create(ctx, "comment_votes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("comment_id").Constrained().CascadeOnDelete()
		table.SmallInteger("value")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Unique("user_id", "comment_id")
		table.Index("comment_id", "created_at")

		table.Check("comment_votes_value_check", "value in (-1, 1)")
	})
}
