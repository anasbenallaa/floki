package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStampToOrganizationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "organizations", func(table *schema.Blueprint) {
		table.String("stamp_path").Nullable()
	})
}
