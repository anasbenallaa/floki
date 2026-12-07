package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTagToStorageKeysTable(ctx context.Context) error {
	return schema.Alter(ctx, "storage_keys", func(table *schema.Blueprint) {
		table.String("tag").Nullable()
	})
}
