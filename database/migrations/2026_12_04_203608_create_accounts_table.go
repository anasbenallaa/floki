package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.String("type")
		table.String("provider").Nullable()
		table.String("currency")
		table.BigInteger("opening_balance")
		table.Date("opened_on").Nullable()
		table.BigInteger("statement_balance").Nullable()
		table.Date("statement_on").Nullable()
		table.Boolean("is_active")
		table.Timestamps()
	})
}
