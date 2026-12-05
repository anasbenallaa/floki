package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addHouseholdSourceToElectricityStatements tells whether a receipt's household consumption was typed in, which all
// the receipts from before were, or worked out from the total of the household's bill.
func addHouseholdSourceToElectricityStatements(ctx context.Context) error {
	return schema.Alter(ctx, "electricity_statements", func(table *schema.Blueprint) {
		table.String("household_mode").Default("kwh")
		table.BigInteger("household_bill").Nullable()
	})
}
