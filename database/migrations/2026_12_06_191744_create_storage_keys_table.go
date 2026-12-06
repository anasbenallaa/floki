package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStorageKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "storage_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.String("endpoint").Nullable()
		table.String("bucket").Nullable()
		table.String("access_key_id")
		table.Text("secret_access_key")
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
