package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsappAPIKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_api_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("whatsapp_client_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.String("prefix")
		// Only a SHA-256 hash of the key is kept, which finds it without being able to give it back...
		table.String("hash").Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
