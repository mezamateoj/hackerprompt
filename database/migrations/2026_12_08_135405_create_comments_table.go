package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("prompt_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.BigInteger("parent_id").Nullable()
		table.Text("body")
		table.Integer("upvotes").Default(0)
		table.Integer("downvotes").Default(0)
		table.Integer("score").Default(0)
		table.Timestamp("deleted_at").Nullable()
		table.Timestamp("hidden_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		// Target of the composite key below: a reply must be on its parent's prompt.
		table.Unique("id", "prompt_id")
		table.Foreign("parent_id", "prompt_id").References("comments", "id", "prompt_id").CascadeOnDelete()

		table.Index("prompt_id", "created_at")
		table.Index("user_id", "created_at")
		table.Index("parent_id")

		table.Check("comments_body_check", "char_length(btrim(body)) between 1 and 10000")
		table.Check("comments_votes_check", "upvotes >= 0 and downvotes >= 0")
		table.Check("comments_score_check", "score = upvotes - downvotes")
		table.Check("comments_parent_check", "parent_id is null or parent_id <> id")
	})
}
