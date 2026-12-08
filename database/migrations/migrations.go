package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_08_135401_create_prompts_table", Run: createPromptsTable},
	{Name: "2026_12_08_135405_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_08_135408_create_prompt_votes_table", Run: createPromptVotesTable},
	{Name: "2026_12_08_135412_create_comment_votes_table", Run: createCommentVotesTable},
	{Name: "2026_12_08_135415_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_08_135419_create_prompt_tag_table", Run: createPromptTagTable},
	{Name: "2026_12_08_135422_create_flags_table", Run: createFlagsTable},
}
