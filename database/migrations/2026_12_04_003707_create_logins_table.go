package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLoginsTable(ctx context.Context) error {
	return schema.Create(ctx, "logins", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.JSONB("websites")
		table.String("username").Nullable()
		table.Text("password")
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
