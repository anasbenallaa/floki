package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExpenseSheetsTable(ctx context.Context) error {
	return schema.Create(ctx, "expense_sheets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.JSONB("lines")
		table.Timestamps()

		table.Unique("organization_id", "year")
	})
}
