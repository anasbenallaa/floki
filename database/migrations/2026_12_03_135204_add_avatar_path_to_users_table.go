package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAvatarPathToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("avatar_path").Nullable()
	})
}
