package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLockedMonthsTable(ctx context.Context) error {
	return schema.Create(ctx, "locked_months", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.Integer("month")
		table.Timestamps()

		table.Unique("organization_id", "year", "month")
	})
}
