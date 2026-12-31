package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds what the Stripe webhook sync remembers. No table that was there before changes.
func createStripeSyncTables(ctx context.Context) error {
	err := schema.Create(ctx, "stripe_syncs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("event_id")
		table.String("event_type")
		table.Text("report")
		table.Boolean("failed")
		table.Timestamps()

		table.Index("organization_id", "id")
	})
	if err != nil {
		return err
	}

	// A Stripe charge, balance transaction, payout, or refund that was taken once isn't taken again,
	// even when its transaction is edited or deleted.
	return schema.Create(ctx, "stripe_imports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("external_id")
		table.String("event_type")
		table.Timestamps()

		table.Unique("account_id", "external_id")
	})
}
