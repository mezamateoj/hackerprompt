package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPromptVotesTable(ctx context.Context) error {
	return schema.Create(ctx, "prompt_votes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("prompt_id").Constrained().CascadeOnDelete()
		table.SmallInteger("value")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		// One vote per user per prompt. Leading with user_id also serves
		// "which of these prompts did I vote on" for a feed page.
		table.Unique("user_id", "prompt_id")
		table.Index("prompt_id", "created_at")

		table.Check("prompt_votes_value_check", "value in (-1, 1)")
	})
}
