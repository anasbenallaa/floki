package assistant

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/ai"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Summary is a conversation as the list of past chats shows it.
type Summary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
}

// ErrNotFound is a conversation that isn't the user's, or doesn't exist.
var ErrNotFound = errors.New("conversation not found")

// Conversations lists the user's chats with the assistant, the most recently used first.
func Conversations(ctx context.Context) ([]Summary, error) {
	rows, err := ai.Conversations().ListFor(ctx, ai.OwnerFromContext(ctx), 0)
	if err != nil {
		return nil, err
	}

	list := []Summary{}
	for _, row := range rows {
		if row.Agent == agentName {
			list = append(list, Summary{ID: string(row.ID), Title: row.Title, UpdatedAt: row.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")})
		}
	}

	return list, nil
}

// Open is one conversation of the user.
func Open(ctx context.Context, id string) (Chat, error) {
	if err := owned(ctx, id); err != nil {
		return Chat{}, err
	}

	return load(ctx, ai.ConversationID(id))
}

// Blank is an empty conversation, with the user's list of chats.
func Blank(ctx context.Context) (Chat, error) {
	return empty(ctx)
}

// Rename changes the title of one conversation of the user.
func Rename(ctx context.Context, id, title string) error {
	if err := owned(ctx, id); err != nil {
		return err
	}

	title = strings.Join(strings.Fields(title), " ")
	if utf8.RuneCountInString(title) > 80 {
		title = string([]rune(title)[:80])
	}
	_, err := db.Table("agent_conversations").WhereEq("id", id).
		WhereEq("user_id", ai.OwnerFromContext(ctx).UserID).
		Update(ctx, db.Values{"title": title})

	return err
}

// Delete removes one conversation of the user, with its messages and the cards it prepared. Nothing in the books
// changes: a transaction that was confirmed from it stays.
func Delete(ctx context.Context, id string) error {
	if err := owned(ctx, id); err != nil {
		return err
	}
	if err := ai.Conversations().Delete(ctx, ai.ConversationID(id), ai.OwnerFromContext(ctx)); err != nil {
		return err
	}
	if _, err := model.Query[models.AssistantMCPFollowup]().
		WhereEq("user_id", models.CurrentUser(ctx).ID).WhereEq("conversation_id", id).Delete(ctx); err != nil {
		return err
	}
	_, err := model.Query[models.AssistantProposal]().
		WhereEq("user_id", models.CurrentUser(ctx).ID).WhereEq("conversation_id", id).Delete(ctx)

	return err
}

// owned refuses a conversation that isn't the user's chat with the assistant.
func owned(ctx context.Context, id string) error {
	row, err := ai.Conversations().Find(ctx, ai.ConversationID(id), ai.OwnerFromContext(ctx))
	if _, missing := errors.AsType[*ai.ConversationNotFoundError](err); missing {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if row.Agent != agentName {
		return ErrNotFound
	}

	return nil
}
