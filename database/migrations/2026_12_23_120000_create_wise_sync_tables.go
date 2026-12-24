package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds what the sync with Wise remembers. No table that was there before changes.
func createWiseSyncTables(ctx context.Context) error {
	err := schema.Create(ctx, "wise_syncs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.Text("report")
		table.Boolean("failed")
		table.Timestamps()

		table.Index("organization_id", "id")
	})
	if err != nil {
		return err
	}

	// A movement of Wise that was taken once isn't taken again, even when its transaction is edited or deleted...
	return schema.Create(ctx, "wise_imports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("reference")
		table.String("direction")
		table.Timestamps()

		table.Unique("account_id", "reference", "direction")
	})
}
