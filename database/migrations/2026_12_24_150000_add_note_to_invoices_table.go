package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A note is only for the invoices that the user writes one on, like when the money came from someone else's account.
// The ones without stay as they were.
func addNoteToInvoicesTable(ctx context.Context) error {
	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.Text("note").Nullable()
	})
}
