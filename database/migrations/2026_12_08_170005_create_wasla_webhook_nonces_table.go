package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The nonces of the webhooks of Wasla that came in lately: each one is good once, so a captured request can't be
// taken again.
func createWaslaWebhookNoncesTable(ctx context.Context) error {
	return schema.Create(ctx, "wasla_webhook_nonces", func(table *schema.Blueprint) {
		table.ID()
		table.String("nonce").Unique()
		table.Timestamp("received_at").Index()
	})
}
