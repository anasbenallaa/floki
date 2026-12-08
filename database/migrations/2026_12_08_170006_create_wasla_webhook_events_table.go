package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The events of Wasla that Floki took, by session and Wasla's ID, as Wasla retries an event for about a day when it doesn't
// know that Floki got it.
func createWaslaWebhookEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "wasla_webhook_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("event_id")
		table.String("session")
		table.String("type")
		table.Timestamp("occurred_at")
		table.Timestamp("received_at").Index()

		table.Unique("session", "event_id")
	})
}
