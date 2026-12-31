package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds the PDF exports of the self-employed invoices that wait in the queue. No table that was there before changes.
func createInvoiceExportsTable(ctx context.Context) error {
	return schema.Create(ctx, "invoice_exports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("year")
		// Quarter is 0 for the whole year.
		table.BigInteger("quarter")
		table.String("status")
		table.String("fingerprint").Nullable()
		table.String("path").Nullable()
		table.String("filename")
		// TokenHash is only set while the headless browser draws the PDF.
		table.String("token_hash").Nullable()
		table.BigInteger("attempts")
		table.Timestamp("started_at").Nullable()
		table.Timestamps()

		table.Index("status", "id")
		table.Index("organization_id", "year", "quarter")
	})
}
