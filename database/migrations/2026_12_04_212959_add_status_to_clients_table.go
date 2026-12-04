package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStatusToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.String("status").Default("active")
	})
}
