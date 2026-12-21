package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Stores WhatsApp download keys for received media so Floki can stream attachments on demand without keeping raw bytes.
func createWhatsappInboundMediaTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_inbound_media", func(table *schema.Blueprint) {
		table.ID()
		table.String("session_id")
		table.String("message_id")
		table.String("chat")
		table.String("type")
		table.String("mimetype").Nullable()
		table.String("file_name").Nullable()
		table.BigInteger("size").Default(0)
		table.Text("direct_path")
		table.Text("media_key")
		table.Text("file_sha256").Nullable()
		table.Text("file_enc_sha256").Nullable()
		table.Timestamp("message_at").Nullable()
		table.Timestamp("created_at").Index()
		table.Timestamp("updated_at")

		table.Unique("session_id", "message_id")
	})
}
