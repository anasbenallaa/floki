package whatsapp

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// DBStore keeps the session_id -> device JID mapping in Floki's whatsapp_numbers table.
// The Signal/device keys themselves live in the whatsmeow_* tables of the same Postgres database.
type DBStore struct{}

func (DBStore) Sessions(ctx context.Context) ([]StoredSession, error) {
	var rows []struct {
		SessionID string `db:"session_id"`
		JID       string `db:"jid"`
	}
	if err := db.Table("whatsapp_numbers").WhereNotNull("jid").OrderBy("id").Select("session_id", "jid").GetInto(ctx, &rows); err != nil {
		return nil, err
	}

	sessions := make([]StoredSession, 0, len(rows))
	for _, row := range rows {
		if row.JID == "" {
			continue
		}
		sessions = append(sessions, StoredSession{ID: row.SessionID, JID: row.JID})
	}

	return sessions, nil
}

func (DBStore) Save(ctx context.Context, id, jid string) error {
	_, err := db.Table("whatsapp_numbers").WhereEq("session_id", id).Update(ctx, db.Values{
		"jid":        jid,
		"updated_at": time.Now().UTC(),
	})

	return err
}

func (DBStore) Unlink(ctx context.Context, id string) error {
	_, err := db.Table("whatsapp_numbers").WhereEq("session_id", id).Update(ctx, db.Values{
		"jid":        nil,
		"qr":         nil,
		"qr_image":   nil,
		"pair_code":  nil,
		"updated_at": time.Now().UTC(),
	})

	return err
}
