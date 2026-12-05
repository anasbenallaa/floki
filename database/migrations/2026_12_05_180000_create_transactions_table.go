package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.Date("date")
		table.ForeignID("account_id").Nullable().Index().Constrained().NoActionOnDelete()
		table.ForeignID("to_account_id").Nullable().Index().References("accounts").NoActionOnDelete()
		table.BigInteger("amount")
		table.String("currency")
		table.BigInteger("fee")
		table.BigInteger("to_amount").Nullable()
		table.Double("usd_rate")
		table.Double("mad_rate")
		table.String("category").Nullable()
		table.ForeignID("client_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("counterparty").Nullable()
		table.String("description").Nullable()
		table.Text("note").Nullable()
		table.Boolean("is_draft")
		table.Timestamps()

		table.Index("organization_id", "date")
	})
}
