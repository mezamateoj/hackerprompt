# Data model

Status: **implemented** (migrations in `database/migrations`, models in `models/`, rules tested in `tests/feature/data_model_test.go`). Postgres only.
Built against the Laravel Go v0.2.0 docs: `schema.md`, `models.md`, `model-relationships.md`, `migrations.md`, `passwords.md`.

## Principles

1. **The database enforces the rules it can.** Foreign keys, unique indexes and check constraints, not only app code. A bug or a second code path can't then create a duplicate vote or an orphan comment.
2. **Real foreign keys everywhere.** No polymorphic `votable_type/votable_id` columns: Postgres can't put a foreign key on those. One votes table per thing you can vote on.
3. **`bigint` identity primary keys** (`table.ID()`). The ORM expects an `ID` field. They're small, fast to join and naturally ordered. URLs use `/p/{id}/{slug}`; the slug is only cosmetic.
4. **Counters live on the row** (`upvotes`, `downvotes`, `score`, `comment_count`). A check constraint `score = upvotes - downvotes` means the score can never disagree with its two counts. (Not a generated column: the ORM writes every non-zero field on save, and Postgres refuses writes to generated columns.) Feeds never need `COUNT(*)`.
5. **Content is never hard-deleted by users.** `deleted_at` is set when the author deletes and `hidden_at` when a moderator hides, so threads keep their shape ("[deleted]") and actions can be audited.
6. **Everything is UTC**: `timestamp` columns, as the framework writes them. `created_at` and `updated_at` are `NOT NULL DEFAULT now()` (the framework's `Timestamps()` makes them nullable).

## Tables

### users (edit the existing starter migration; it hasn't shipped)

| Column | Type | Notes |
|---|---|---|
| id | bigint PK | |
| username | varchar(20) | Shown as typed. Unique **case-insensitive**: `UNIQUE (lower(username))`. Check `^[A-Za-z0-9_-]{2,20}$` |
| email | varchar(255) | Stored lowercased by the app. `UNIQUE` |
| email_verified_at | timestamp null | |
| password | varchar(255) | bcrypt hash |
| remember_token | varchar(100) null | framework |
| about | text null | profile bio, like HN |
| karma | integer default 0 | Sum of the votes on your content. Can go negative |
| is_admin | boolean default false | |
| banned_at | timestamp null | |
| created_at, updated_at | timestamp | |

The starter's `name` column is replaced by `username`. Password reset tokens live in the cache (Valkey), so they need no table.

### prompts

| Column | Type | Notes |
|---|---|---|
| id | bigint PK | |
| user_id | FK → users, **restrict on delete** | Accounts are anonymized, never hard-deleted while they have content |
| title | varchar(200) | check `char_length(trim(title)) > 0` |
| slug | varchar(220) | derived from the title, not unique |
| body | text | The prompt. check: 1 to 20,000 characters |
| description | text null | "What it's for / how to use it" |
| example_output | text null | |
| body_hash | char(64) | sha256 of the normalized body. **Partial unique** `WHERE deleted_at IS NULL`: blocks duplicates, allows re-posting a deleted prompt |
| upvotes | integer default 0 | check `>= 0` |
| downvotes | integer default 0 | check `>= 0` |
| score | integer default 0 | check `score = upvotes - downvotes` |
| comment_count | integer default 0 | check `>= 0` |
| hot_rank | double default 0 | recomputed by the scheduler |
| deleted_at | timestamp null | the author deleted it |
| hidden_at | timestamp null | a moderator hid it |
| created_at, updated_at | timestamp | |

Indexes:
- `(user_id, created_at)` for profile pages
- `(hot_rank DESC)` partial `WHERE deleted_at IS NULL AND hidden_at IS NULL` for the front page
- `(created_at DESC)`, same partial, for New and for leaderboards by posting period (the leaderboard index gets tuned once its design is decided)

### comments

| Column | Type | Notes |
|---|---|---|
| id | bigint PK | |
| prompt_id | FK → prompts, cascade on delete | |
| user_id | FK → users, restrict on delete | |
| parent_id | bigint null | reply-to |
| body | text | check: 1 to 10,000 characters |
| upvotes, downvotes, score | integer | same rules as prompts |
| deleted_at, hidden_at | timestamp null | |
| created_at, updated_at | timestamp | |

- **The parent must be in the same prompt**, enforced by the database: `UNIQUE (id, prompt_id)` plus a composite FK `(parent_id, prompt_id) → comments(id, prompt_id)`. A reply can never point to a comment on a different prompt.
- Indexes: `(prompt_id, created_at)` to load a thread in one query (the app builds the tree), `(user_id, created_at)` for profiles, and `(parent_id)` for the FK.

### prompt_votes and comment_votes (same shape)

| Column | Type | Notes |
|---|---|---|
| id | bigint PK | the ORM needs one |
| user_id | FK → users, cascade on delete | |
| prompt_id / comment_id | FK, cascade on delete | |
| value | smallint | check `value IN (-1, 1)` |
| created_at, updated_at | timestamp | updated_at changes when a vote flips |

- `UNIQUE (user_id, prompt_id)`: **one vote per user per item**, enforced. It also serves "which of these 30 prompts did I vote on" for the feed's arrows.
- `INDEX (prompt_id, created_at)`: for the FK, and for leaderboards that count *votes cast in a period* if that's the design you choose.
- Removing a vote deletes the row. Flipping a vote updates `value`.

### tags and prompt_tag

| tags | |
|---|---|
| id | bigint PK |
| name | varchar(40), e.g. "Claude", "coding" |
| slug | varchar(40) **UNIQUE** |

`prompt_tag (prompt_id FK cascade, tag_id FK cascade, PRIMARY KEY (prompt_id, tag_id))`, plus `INDEX (tag_id, prompt_id)` for tag pages. This is the framework's `belongs_to_many` convention. Max 3 tags per prompt, checked by the app.

### flags

One table with an **exactly-one-target** check, so it keeps real FKs without needing two tables:

| Column | Type | Notes |
|---|---|---|
| id | bigint PK | |
| user_id | FK → users, cascade | who flagged |
| prompt_id | FK null, cascade | |
| comment_id | FK null, cascade | |
| reason | varchar(20) | check `IN ('spam','offensive','duplicate','other')` |
| note | text null | |
| resolved_at | timestamp null | |
| created_at, updated_at | timestamp | |

- check `num_nonnulls(prompt_id, comment_id) = 1`
- Partial unique `(user_id, prompt_id) WHERE prompt_id IS NOT NULL`, same for comments: one flag per user per item.

## Relationships (Go models)

```
User    has_many    Prompt, Comment, PromptVote, CommentVote, Flag
Prompt  belongs_to  User;  has_many Comment, PromptVote;  belongs_to_many Tag
Comment belongs_to  Prompt, User, Parent(Comment);  has_many Replies(Comment), CommentVote
Tag     belongs_to_many Prompt
```

## Writes that touch more than one table (one transaction each)

| Action | Writes |
|---|---|
| Vote / flip / unvote a prompt | upsert or delete `prompt_votes` → adjust `prompts.upvotes/downvotes` → adjust the author's `users.karma` |
| Same for a comment | same pattern |
| Post a comment | insert `comments` → `prompts.comment_count + 1` |

App-level rules: no voting on your own items, and no voting on deleted or hidden items. A nightly job recomputes every counter from the source rows to catch drift.

## Set by the models, not by callers

- `Prompt`: `slug` (from the title) and `body_hash` (sha256 of the body, lowercased with whitespace collapsed) on create and when title/body change.
- `User`: `email` trimmed and lowercased on create and update. The database also checks `email = lower(email)`.
- `Tag`: `slug` from the name when not given.

## Not modelled yet

- Leaderboard snapshots (`period_winners`) wait for the leaderboard design.
- Full-text search: a `tsvector` index on title + body, added when search lands.
- Bookmarks, follows and notifications come later. Each is one more table with the same FK and unique pattern.
