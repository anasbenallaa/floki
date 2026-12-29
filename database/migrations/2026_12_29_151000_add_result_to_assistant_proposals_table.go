package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A confirmed card keeps what its tool answered, like the QR code of a WhatsApp number that was added.
func addResultToAssistantProposalsTable(ctx context.Context) error {
	return schema.Alter(ctx, "assistant_proposals", func(table *schema.Blueprint) {
		table.Text("result").Nullable()
	})
}
