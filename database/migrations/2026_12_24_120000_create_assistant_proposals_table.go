package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds the transactions that wait for the user to confirm them. No table that was there before changes.
func createAssistantProposalsTable(ctx context.Context) error {
	return schema.Create(ctx, "assistant_proposals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("conversation_id").Length(36)
		table.Text("arguments")
		table.Text("lines")
		table.String("status").Length(24)
		table.Text("error").Nullable()
		table.BigInteger("transaction_id").Nullable()
		table.Timestamps()

		table.Index("user_id", "conversation_id", "id")
	})
}
