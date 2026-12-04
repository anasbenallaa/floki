package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLoanPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "loan_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("loan_id").Index().Constrained().CascadeOnDelete()
		table.BigInteger("amount")
		table.Date("date")
		table.String("note").Nullable()
		table.Timestamps()
	})
}
