package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A card can now prepare any change that a tool makes, not only a transaction. The cards that were there before
// have no tool, and are transactions.
func addToolToAssistantProposalsTable(ctx context.Context) error {
	return schema.Alter(ctx, "assistant_proposals", func(table *schema.Blueprint) {
		table.String("tool").Length(64).Nullable()
	})
}
