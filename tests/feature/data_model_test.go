package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// assertRejected runs write in a savepoint and checks that Postgres refused
// it with the named constraint. The savepoint keeps the test's transaction
// usable after the error.
func assertRejected(t *testing.T, client *laraveltest.Client, constraint string, write func(ctx context.Context) error) {
	t.Helper()
	err := db.Transaction(client.Context(), write)
	if err == nil {
		t.Fatalf("expected %s to reject the write, but it succeeded", constraint)
	}
	if !strings.Contains(err.Error(), constraint) {
		t.Fatalf("expected %s to reject the write, got: %v", constraint, err)
	}
}

func assertAccepted(t *testing.T, client *laraveltest.Client, write func(ctx context.Context) error) {
	t.Helper()
	if err := db.Transaction(client.Context(), write); err != nil {
		t.Fatalf("expected the write to succeed, got: %v", err)
	}
}

func newUser(username, email string) *models.User {
	return &models.User{Username: username, Email: email, Password: "x"}
}

// Users

func TestUsernamesAreUniqueIgnoringCase(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User.State(factories.Username("Mateo")))

	assertRejected(t, client, "users_username_lower_unique", func(ctx context.Context) error {
		return model.Create(ctx, newUser("mateo", "other@example.com"))
	})
}

func TestUsernamesMustMatchTheFormat(t *testing.T) {
	client := tests.New(t)

	for _, bad := range []string{"a", "has space", "dot.name", "emoji😀"} {
		assertRejected(t, client, "users_username_format_check", func(ctx context.Context) error {
			return model.Create(ctx, newUser(bad, bad+"@example.com"))
		})
	}
	// Over 20 characters fails on the column's length before the check runs.
	assertRejected(t, client, "character varying(20)", func(ctx context.Context) error {
		return model.Create(ctx, newUser("waytoolongusername_123", "long@example.com"))
	})
}

func TestEmailsAreStoredLowercaseAndUniqueIgnoringCase(t *testing.T) {
	client := tests.New(t)
	user := newUser("first", "  Someone@Example.COM ")
	assertAccepted(t, client, func(ctx context.Context) error { return model.Create(ctx, user) })

	if user.Email != "someone@example.com" {
		t.Fatalf("email stored as %q", user.Email)
	}
	assertRejected(t, client, "users_email_unique", func(ctx context.Context) error {
		return model.Create(ctx, newUser("second", "SOMEONE@example.com"))
	})
}

func TestAUserWithPromptsCantBeHardDeleted(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt)

	assertRejected(t, client, "prompts_user_id_foreign", func(ctx context.Context) error {
		_, err := db.Exec(ctx, "delete from users where id = ?", prompt.UserID)
		return err
	})
}

// Prompts

func TestPromptSlugAndBodyHashAreSetByTheModel(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt, func(p *models.Prompt) { p.Title = "Write a Haiku about Go!" })

	if prompt.Slug != "write-a-haiku-about-go" {
		t.Fatalf("slug = %q", prompt.Slug)
	}
	if prompt.BodyHash != models.PromptBodyHash(prompt.Body) {
		t.Fatal("body_hash doesn't match the body")
	}

	assertAccepted(t, client, func(ctx context.Context) error {
		return model.Update(ctx, &prompt, db.Values{"title": "Renamed prompt", "body": "A new body"})
	})
	if prompt.Slug != "renamed-prompt" || prompt.BodyHash != models.PromptBodyHash("A new body") {
		t.Fatalf("update didn't refresh slug/hash: %q %q", prompt.Slug, prompt.BodyHash)
	}
}

func TestALivePromptCantBePostedTwice(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Prompt.State(factories.PromptBody("Explain   this code\nstep by step")))
	author := client.Create(factories.User)

	// Same text with different case and whitespace is still a duplicate.
	assertRejected(t, client, "prompts_body_hash_live_unique", func(ctx context.Context) error {
		return model.Create(ctx, &models.Prompt{UserID: author.ID, Title: "Copy", Body: "explain this code step by step"})
	})
}

func TestADeletedPromptCanBePostedAgain(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Prompt.State(factories.PromptBody("Reusable prompt"), factories.DeletedPrompt))
	author := client.Create(factories.User)

	assertAccepted(t, client, func(ctx context.Context) error {
		return model.Create(ctx, &models.Prompt{UserID: author.ID, Title: "Again", Body: "Reusable prompt"})
	})
}

func TestPromptScoreMustEqualUpvotesMinusDownvotes(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt)

	assertRejected(t, client, "prompts_score_check", func(ctx context.Context) error {
		return model.Update(ctx, &prompt, db.Values{"upvotes": 3})
	})
	assertAccepted(t, client, func(ctx context.Context) error {
		return model.Update(ctx, &prompt, db.Values{"upvotes": 3, "downvotes": 1, "score": 2})
	})
}

func TestPromptBodyCantBeBlank(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)

	assertRejected(t, client, "prompts_body_check", func(ctx context.Context) error {
		return model.Create(ctx, &models.Prompt{UserID: author.ID, Title: "Blank", Body: "   "})
	})
}

func TestDeletingAPromptRemovesItsCommentsVotesAndTags(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt)
	client.Create(factories.Comment.For("prompt", prompt))
	client.Create(factories.PromptVote.For("prompt", prompt))
	tag := client.Create(factories.Tag)
	assertAccepted(t, client, func(ctx context.Context) error { return model.Attach(ctx, &prompt, "tags", tag) })

	assertAccepted(t, client, func(ctx context.Context) error { return model.Delete(ctx, &prompt) })

	for _, table := range []string{"comments", "prompt_votes", "prompt_tag"} {
		count, err := db.SelectOne[int64](client.Context(), "select count(*) from "+table+" where prompt_id = ?", prompt.ID)
		if err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("%s still has %d rows for the deleted prompt", table, count)
		}
	}
}

// Comments

func TestAReplyMustBeOnItsParentsPrompt(t *testing.T) {
	client := tests.New(t)
	parent := client.Create(factories.Comment)
	otherPrompt := client.Create(factories.Prompt)

	assertRejected(t, client, "comments_parent_id_prompt_id_foreign", func(ctx context.Context) error {
		return model.Create(ctx, &models.Comment{
			PromptID: otherPrompt.ID, UserID: parent.UserID, ParentID: &parent.ID, Body: "wrong thread",
		})
	})
}

func TestRepliesLoadThroughTheParent(t *testing.T) {
	client := tests.New(t)
	parent := client.Create(factories.Comment)
	reply := client.Create(factories.Comment.State(factories.ReplyTo(parent)))

	assertAccepted(t, client, func(ctx context.Context) error { return model.Load(ctx, &parent, "replies") })
	if len(parent.Replies) != 1 || parent.Replies[0].ID != reply.ID {
		t.Fatalf("replies = %+v", parent.Replies)
	}
}

// Votes

func TestAUserVotesOncePerPrompt(t *testing.T) {
	client := tests.New(t)
	vote := client.Create(factories.PromptVote)

	assertRejected(t, client, "prompt_votes_user_id_prompt_id_unique", func(ctx context.Context) error {
		return model.Create(ctx, &models.PromptVote{UserID: vote.UserID, PromptID: vote.PromptID, Value: models.Downvote})
	})
}

func TestAUserVotesOncePerComment(t *testing.T) {
	client := tests.New(t)
	vote := client.Create(factories.CommentVote)

	assertRejected(t, client, "comment_votes_user_id_comment_id_unique", func(ctx context.Context) error {
		return model.Create(ctx, &models.CommentVote{UserID: vote.UserID, CommentID: vote.CommentID, Value: models.Upvote})
	})
}

func TestVotesAreOnlyPlusOrMinusOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	prompt := client.Create(factories.Prompt)

	assertRejected(t, client, "prompt_votes_value_check", func(ctx context.Context) error {
		return model.Create(ctx, &models.PromptVote{UserID: user.ID, PromptID: prompt.ID, Value: 2})
	})
	assertAccepted(t, client, func(ctx context.Context) error {
		return model.Create(ctx, &models.PromptVote{UserID: user.ID, PromptID: prompt.ID, Value: models.Downvote})
	})
}

// Tags

func TestATagIsAttachedToAPromptOnce(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt)
	tag := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "Claude Code" })

	if tag.Slug != "claude-code" {
		t.Fatalf("slug = %q", tag.Slug)
	}
	assertAccepted(t, client, func(ctx context.Context) error { return model.Attach(ctx, &prompt, "tags", tag) })
	assertRejected(t, client, "prompt_tag_pkey", func(ctx context.Context) error {
		return model.Attach(ctx, &prompt, "tags", tag)
	})
}

// Flags

func TestAFlagTargetsExactlyOneThing(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	comment := client.Create(factories.Comment)

	assertRejected(t, client, "flags_target_check", func(ctx context.Context) error {
		return model.Create(ctx, &models.Flag{UserID: user.ID, Reason: models.FlagSpam})
	})
	assertRejected(t, client, "flags_target_check", func(ctx context.Context) error {
		return model.Create(ctx, &models.Flag{
			UserID: user.ID, PromptID: &comment.PromptID, CommentID: &comment.ID, Reason: models.FlagSpam,
		})
	})
}

func TestAUserFlagsAPromptOnce(t *testing.T) {
	client := tests.New(t)
	flag := client.Create(factories.Flag)

	assertRejected(t, client, "flags_user_prompt_unique", func(ctx context.Context) error {
		return model.Create(ctx, &models.Flag{UserID: flag.UserID, PromptID: flag.PromptID, Reason: models.FlagOther})
	})
}

func TestFlagReasonsAreFixed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	prompt := client.Create(factories.Prompt)

	assertRejected(t, client, "flags_reason_check", func(ctx context.Context) error {
		return model.Create(ctx, &models.Flag{UserID: user.ID, PromptID: &prompt.ID, Reason: "boring"})
	})
}
