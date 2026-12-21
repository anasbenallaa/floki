package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Additive columns for Floki's embedded WhatsApp engine: per-number send pacing and outbound message queueing.
func addPacingAndQueueToWhatsappTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "whatsapp_numbers", func(table *schema.Blueprint) {
		table.Integer("min_interval_seconds").Nullable()
		table.Timestamp("next_send_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.Timestamp("scheduled_at").Nullable().Index()
		table.Integer("attempts").Nullable()
		table.JSONB("outgoing_media").Nullable()
	})
}
