package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoiceDesignsTable(ctx context.Context) error {
	return schema.Create(ctx, "invoice_designs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("is_default")
		table.JSONB("layout")
		table.Timestamps()
	})
}
