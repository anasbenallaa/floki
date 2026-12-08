package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsappMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("whatsapp_number_id").Constrained().CascadeOnDelete()
		table.ForeignID("whatsapp_chat_id").Constrained().CascadeOnDelete()
		table.ForeignID("whatsapp_client_id").Nullable().Constrained().NullOnDelete()
		// WhatsApp's ID of the message, which a message that Floki sends only gets once it's out...
		table.String("message_id").Nullable()
		// Floki's own name for a message that it sends, which Wasla repeats when it tells what came of it...
		table.String("ref").Nullable().Unique()
		// ...and Wasla's ID of it, from its answer.
		table.String("wasla_id").Nullable()
		table.String("direction")
		table.String("sender_jid").Nullable()
		table.String("sender_name").Nullable()
		table.Text("body")
		table.String("kind").Default("text")
		table.Timestamp("sent_at")
		table.String("status")
		table.String("error").Nullable()
		table.JSONB("media").Nullable()
		table.String("quoted_message_id").Nullable()
		table.String("quoted_sender").Nullable()
		table.Text("quoted_preview").Nullable()
		// Reactions by who reacted, and when the message was edited or deleted for everyone.
		table.JSONB("reactions").Nullable()
		table.Timestamp("edited_at").Nullable()
		table.Timestamp("deleted_at").Nullable()
		table.JSONB("raw").Nullable()
		table.Timestamps()

		table.Unique("whatsapp_number_id", "message_id")
		table.Index("whatsapp_chat_id", "sent_at", "id")
	})
}
