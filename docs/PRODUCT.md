# HackerPrompt — product notes

Hacker News for prompts: people share prompts, vote on them, and comment.
Goal: simple, no friction. A visitor finds a good prompt and copies it in under 5 seconds.

## Decided

- **Stack:** Laravel Go (Go 1.27+) + Inertia + React, Postgres, Valkey (cache, rate limits, sessions), deployed on Laravel Cloud.
- **Rendering:** server-side routing through Inertia, React pages. Prompt pages must be indexable.
- **Auth:** email + password, like HN. bcrypt hashes, password reset by email. No OAuth.
- **Voting:** upvotes **and downvotes** on prompts and comments. One vote per user per item, can be changed or removed. Score = ups − downs. No voting on your own items.
- **Anonymous browsing:** anyone can read. Login needed to post, vote, comment.

## Open

- **Leaderboards (daily / weekly / monthly):** design pending from Mateo.
- Downvote gating (e.g. minimum karma or account age) — not decided; default is everyone can downvote.
- Model tags, example output in v1 or later.

## v1 scope

| Area | What it does |
|---|---|
| Feeds | Front page by "hot" (HN-style decay), New, leaderboards |
| Prompt page | Title, prompt body (monospace, one-click copy), optional note, optional example output, optional model tag, comments |
| Posting | One form: title, prompt, optional note and tag |
| Voting | Up/down on prompts and comments |
| Comments | Threaded, plain text with light markdown, editable ~10 min |
| Users | Username, profile with prompts, comments, karma |
| Moderation | Flag button, admin hide/delete, rate limits |

Later: search, tag filters, remix/fork, prompt variables (`{{input}}`), bookmarks, RSS, API.

## Data model (draft)

```
users     (id, username UNIQUE, email UNIQUE, password_hash, karma, is_admin, created_at)
prompts   (id, user_id, title, body, note, example_output, model_tag,
           body_hash UNIQUE, score, comment_count, hot_rank,
           status[active|hidden|deleted], created_at)
comments  (id, prompt_id, user_id, parent_id NULL, body, score, status, created_at)
votes     (user_id, target_type[prompt|comment], target_id, value[+1|-1], created_at,
           PRIMARY KEY (user_id, target_type, target_id))
flags     (user_id, target_type, target_id, reason, created_at)
```

- `score` and `comment_count` are stored on the row and updated in the same transaction as the vote/comment. A nightly job recomputes them to catch drift.
- Hot rank: `(score - 1) / (age_hours + 2)^1.8`, recomputed every minute by the scheduler for recent prompts.
- Duplicate prompts blocked by hash of the normalized body; link to the original.

## Abuse

- Rate limits in Valkey: posts/hour, votes/minute, cooldown for new accounts.
- Hidden/deleted items drop out of all rankings.
- Later: voting-ring detection.
