package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Income that a client in France paid in euros has no dirhams until the bank credits them: the euros are kept here, and
// the day that the dirhams came in. Income in dirhams leaves all three empty.
func addForeignAmountToIncomesTable(ctx context.Context) error {
	return schema.Alter(ctx, "incomes", func(table *schema.Blueprint) {
		table.String("foreign_currency").Nullable()
		table.BigInteger("foreign_amount").Nullable()
		table.Date("converted_on").Nullable()
	})
}
