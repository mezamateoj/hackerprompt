package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPromptsTable(ctx context.Context) error {
	err := schema.Create(ctx, "prompts", func(table *schema.Blueprint) {
		table.ID()
		// Accounts are anonymized, never hard-deleted while they own content.
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("title").Length(200)
		table.String("slug").Length(220)
		table.Text("body")
		table.Text("description").Nullable()
		table.Text("example_output").Nullable()
		table.Char("body_hash").Length(64)
		table.Integer("upvotes").Default(0)
		table.Integer("downvotes").Default(0)
		table.Integer("score").Default(0)
		table.Integer("comment_count").Default(0)
		table.Double("hot_rank").Default(0)
		table.Timestamp("deleted_at").Nullable()
		table.Timestamp("hidden_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("user_id", "created_at")

		table.Check("prompts_title_check", "char_length(btrim(title)) > 0")
		table.Check("prompts_body_check", "char_length(btrim(body)) between 1 and 20000")
		table.Check("prompts_votes_check", "upvotes >= 0 and downvotes >= 0")
		table.Check("prompts_score_check", "score = upvotes - downvotes")
		table.Check("prompts_comment_count_check", "comment_count >= 0")
	})
	if err != nil {
		return err
	}

	return execAll(ctx,
		// Blocks reposting a live prompt; a deleted one may be posted again.
		`create unique index prompts_body_hash_live_unique on prompts (body_hash) where deleted_at is null`,
		`create index prompts_hot_rank_live_index on prompts (hot_rank desc) where deleted_at is null and hidden_at is null`,
		`create index prompts_created_at_live_index on prompts (created_at desc) where deleted_at is null and hidden_at is null`,
	)
}
