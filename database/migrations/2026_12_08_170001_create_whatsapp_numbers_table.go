package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsappNumbersTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_numbers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("whatsapp_client_id").Index().Constrained().CascadeOnDelete()
		// Each number is one session of Wasla, which knows it by this name...
		table.String("session_id").Unique()
		table.String("name")
		table.String("status").Default("pending")
		table.String("phone").Nullable()
		table.String("jid").Nullable()
		table.String("display_name").Nullable()
		table.Text("qr").Nullable()
		table.Text("qr_image").Nullable()
		table.Timestamp("qr_expires_at").Nullable()
		table.String("pair_code").Nullable()
		// When Wasla's latest status happened, so that an older event delivered late can't overwrite it...
		table.Timestamp("status_changed_at").Nullable()
		table.String("error").Nullable()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamps()
	})
}
