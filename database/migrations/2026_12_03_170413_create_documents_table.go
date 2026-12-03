package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Index().Constrained().CascadeOnDelete()
		table.String("type")
		table.String("title")
		table.Integer("year").Nullable()
		table.String("path")
		table.Timestamps()
	})
}
