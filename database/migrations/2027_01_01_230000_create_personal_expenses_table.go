package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds daily personal expenses (MAD), isolated from self-employed and LLC books.
func createPersonalExpensesTable(ctx context.Context) error {
	return schema.Create(ctx, "personal_expenses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("date")
		table.String("label")
		table.BigInteger("amount")
		table.Text("note").Nullable()
		table.Timestamps()

		table.Index("user_id", "date")
	})
}
