package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeclarationsTable(ctx context.Context) error {
	return schema.Create(ctx, "declarations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.Integer("quarter")
		table.BigInteger("revenue")
		table.Date("declared_on")
		table.Timestamps()

		table.Unique("organization_id", "year", "quarter")
	})
}
