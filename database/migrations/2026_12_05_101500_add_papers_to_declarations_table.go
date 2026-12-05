package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPapersToDeclarationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "declarations", func(table *schema.Blueprint) {
		table.String("proof_path").Nullable()
		table.String("payment_notice_path").Nullable()
	})
}
