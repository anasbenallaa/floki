package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLoansTable(ctx context.Context) error {
	return schema.Create(ctx, "loans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Index().Constrained().CascadeOnDelete()
		table.String("type")
		table.String("name")
		table.BigInteger("amount")
		table.Date("date")
		table.Date("due_on").Nullable()
		table.String("note").Nullable()
		table.Timestamps()
	})
}
