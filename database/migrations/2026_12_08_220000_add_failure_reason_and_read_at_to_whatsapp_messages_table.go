package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Why Wasla failed a message (session_logged_out, invalid_recipient...), and when Floki told WhatsApp that the owner
// read a message that came in.
func addFailureReasonAndReadAtToWhatsappMessagesTable(ctx context.Context) error {
	return schema.Alter(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.String("failure_reason").Nullable()
		table.Timestamp("read_at").Nullable()
	})
}
