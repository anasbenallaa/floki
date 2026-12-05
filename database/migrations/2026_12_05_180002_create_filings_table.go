package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFilingsTable(ctx context.Context) error {
	return schema.Create(ctx, "filings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("deadline")
		table.Integer("year")
		table.Date("filed_on")
		table.Timestamps()

		table.Unique("organization_id", "deadline", "year")
	})
}
