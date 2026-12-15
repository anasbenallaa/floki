package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// An invoice to a client in France is in euros. The ones that have no currency are in dirhams, like all that were made
// before.
func addCurrencyToInvoicesTable(ctx context.Context) error {
	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.String("currency").Nullable()
	})
}
