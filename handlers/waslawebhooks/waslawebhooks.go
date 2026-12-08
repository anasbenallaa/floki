// Package waslawebhooks takes the events that Wasla posts about the numbers. Wasla signs them with the secret that
// both share, as no session or CSRF token can come with them.
package waslawebhooks

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/wasla"
)

// eventMemory is how long Floki remembers the events that it took: longer than Wasla retries one (about a day).
const eventMemory = 72 * time.Hour

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if err := wasla.Verify(services.From(r).Wasla.Secret(), r.Header, http.MethodPost, r.URL.RequestURI(), body, now); err != nil {
		if errors.Is(err, wasla.ErrNoSecret) {
			return web.JSON(map[string]string{"message": "Floki has no WASLA_SECRET."}).WithStatus(http.StatusServiceUnavailable)
		}

		return invalid(err.Error())
	}

	// Each nonce is good once, so a request that someone captured can't be taken again while it's fresh.
	if _, err := db.Table("wasla_webhook_nonces").WhereLt("received_at", now.Add(-wasla.NonceLifetime)).Delete(r); err != nil {
		return web.Fail(err)
	}
	taken, err := db.Table("wasla_webhook_nonces").InsertOrIgnore(r, db.Values{
		"nonce": r.Header.Get(wasla.NonceHeader), "received_at": now,
	})
	if err != nil {
		return web.Fail(err)
	}
	if taken == 0 {
		return invalid("replayed nonce")
	}

	event, err := wasla.Parse(body)
	if err != nil || event.ID == "" || event.Type == "" || event.Session == "" {
		return web.JSON(map[string]string{"message": "Invalid event."}).WithStatus(http.StatusUnprocessableEntity)
	}

	// Wasla retries an event that it doesn't know Floki got, so an event is applied once, along with its record.
	duplicate := false
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("wasla_webhook_events").WhereLt("received_at", now.Add(-eventMemory)).Delete(ctx); err != nil {
			return err
		}
		inserted, err := db.Table("wasla_webhook_events").InsertOrIgnore(ctx, db.Values{
			"event_id": event.ID, "session": event.Session, "type": event.Type,
			"occurred_at": occurredAt(event, now), "received_at": now,
		})
		if err != nil {
			return err
		}
		if inserted == 0 {
			duplicate = true

			return nil
		}

		return actions.HandleEvent(ctx, event)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"ok": true, "duplicate": duplicate})
}

func invalid(reason string) *web.Response {
	return web.JSON(map[string]string{"message": "Invalid signature.", "reason": reason}).WithStatus(http.StatusUnauthorized)
}

func occurredAt(event wasla.Event, now time.Time) time.Time {
	if event.OccurredAt.IsZero() {
		return now
	}

	return event.OccurredAt
}
