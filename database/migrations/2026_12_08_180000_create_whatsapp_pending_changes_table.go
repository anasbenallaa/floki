package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The reactions, edits and deletes of Wasla that reached Floki before the message they are about. They're kept for a
// week and applied when that message arrives, in the order they happened.
func createWhatsappPendingChangesTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_pending_changes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("whatsapp_number_id").Constrained().CascadeOnDelete()
		// WhatsApp's ID of the message the change is about...
		table.String("target_message_id")
		table.String("kind")
		// ...who reacted, "me" for the number itself, and empty for an edit or a delete.
		table.String("actor").Default("")
		table.Text("body").Nullable()
		table.Timestamp("occurred_at")
		table.Timestamp("created_at").Index()

		table.Unique("whatsapp_number_id", "target_message_id", "kind", "actor")
	})
}
