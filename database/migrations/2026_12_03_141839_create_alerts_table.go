package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAlertsTable(ctx context.Context) error {
	return schema.Create(ctx, "alerts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("category")
		table.String("title")
		table.Text("description")
		table.String("url")
		table.Timestamp("read_at").Nullable()
		table.Timestamps()
	})
}
