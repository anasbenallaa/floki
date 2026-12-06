package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addWyomingFilingIDToOrganizationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "organizations", func(table *schema.Blueprint) {
		table.String("wyoming_filing_id").Nullable()
	})
}
