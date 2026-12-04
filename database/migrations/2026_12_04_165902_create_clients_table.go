package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClientsTable(ctx context.Context) error {
	return schema.Create(ctx, "clients", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("type")
		table.String("name")
		table.String("country")
		table.JSONB("identifiers")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("address").Nullable()
		table.String("city").Nullable()
		table.String("state").Nullable()
		table.String("zip_code").Nullable()
		table.Timestamps()
	})
}
