package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// When each sender last reacted to a message, so that a reaction delivered late doesn't replace a newer one.
func addChangeTimesToWhatsappMessagesTable(ctx context.Context) error {
	return schema.Alter(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.JSONB("reaction_times").Nullable()
	})
}
