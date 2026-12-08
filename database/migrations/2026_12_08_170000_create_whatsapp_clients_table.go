package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsappClientsTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_clients", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()
	})
}
