package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDashboardCardsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.JSONB("dashboard_cards").Nullable()
	})
}
