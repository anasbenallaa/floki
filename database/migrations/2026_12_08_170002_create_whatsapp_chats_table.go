package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsappChatsTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_chats", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("whatsapp_number_id").Constrained().CascadeOnDelete()
		table.String("chat_jid")
		table.String("name").Nullable()
		table.Boolean("is_group").Default(false)
		table.Text("last_message_preview").Nullable()
		table.Timestamp("last_message_at").Nullable()
		table.Integer("unread_count").Default(0)
		table.Timestamps()

		table.Unique("whatsapp_number_id", "chat_jid")
		table.Index("whatsapp_number_id", "last_message_at")
	})
}
