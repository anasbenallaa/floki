package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncomesTable(ctx context.Context) error {
	return schema.Create(ctx, "incomes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("client_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("client_name").Nullable()
		table.BigInteger("amount")
		table.Date("received_on")
		table.String("note").Nullable()
		table.Timestamps()

		table.Index("organization_id", "received_on")
	})
}
