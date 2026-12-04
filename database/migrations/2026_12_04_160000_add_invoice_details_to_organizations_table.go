package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addInvoiceDetailsToOrganizationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "organizations", func(table *schema.Blueprint) {
		table.String("profession").Nullable()
		table.String("patente").Nullable()
		table.String("phone").Nullable()
		table.String("email").Nullable()
	})
}
