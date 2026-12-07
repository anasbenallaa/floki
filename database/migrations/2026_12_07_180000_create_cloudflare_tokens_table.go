package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCloudflareTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "cloudflare_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.String("tag").Nullable()
		table.Text("token")
		table.String("token_id")
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
