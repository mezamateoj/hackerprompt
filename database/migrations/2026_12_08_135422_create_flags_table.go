package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFlagsTable(ctx context.Context) error {
	err := schema.Create(ctx, "flags", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("prompt_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("comment_id").Nullable().Constrained().CascadeOnDelete()
		table.String("reason").Length(20)
		table.Text("note").Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("flags_target_check", "num_nonnulls(prompt_id, comment_id) = 1")
		table.Check("flags_reason_check", "reason in ('spam', 'offensive', 'duplicate', 'other')")
	})
	if err != nil {
		return err
	}

	return execAll(ctx,
		`create unique index flags_user_prompt_unique on flags (user_id, prompt_id) where prompt_id is not null`,
		`create unique index flags_user_comment_unique on flags (user_id, comment_id) where comment_id is not null`,
		`create index flags_prompt_id_index on flags (prompt_id) where prompt_id is not null`,
		`create index flags_comment_id_index on flags (comment_id) where comment_id is not null`,
		`create index flags_open_index on flags (created_at) where resolved_at is null`,
	)
}
