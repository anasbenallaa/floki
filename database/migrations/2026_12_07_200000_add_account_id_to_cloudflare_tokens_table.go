package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAccountIDToCloudflareTokensTable(ctx context.Context) error {
	return schema.Alter(ctx, "cloudflare_tokens", func(table *schema.Blueprint) {
		table.String("account_id").Nullable()
	})
}
