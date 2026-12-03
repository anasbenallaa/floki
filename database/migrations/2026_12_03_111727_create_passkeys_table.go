package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPasskeysTable(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("passkey_user_id").Default(db.Raw("gen_random_uuid()")).Unique()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "passkeys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.Binary("credential_id").Unique()
		table.Text("credential")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
