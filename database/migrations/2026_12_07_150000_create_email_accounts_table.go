package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmailAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "email_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.String("provider")
		table.String("host").Nullable()
		table.Integer("port").Nullable()
		table.String("encryption").Nullable()
		table.Text("username").Nullable()
		table.Text("password").Nullable()
		table.Text("api_key").Nullable()
		table.String("domain").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
