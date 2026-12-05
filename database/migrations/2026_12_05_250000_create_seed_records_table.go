package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSeedRecordsTable(ctx context.Context) error {
	return schema.Create(ctx, "seed_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.BigInteger("source_id")
		table.BigInteger("record_id")
		table.Timestamps()

		table.Unique("organization_id", "kind", "source_id")
	})
}
