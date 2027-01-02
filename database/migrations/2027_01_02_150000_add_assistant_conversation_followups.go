package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAssistantConversationFollowups(ctx context.Context) error {
	if err := schema.Alter(ctx, "assistant_proposals", func(table *schema.Blueprint) {
		table.String("anchor_id").Length(36).Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "assistant_mcp_followups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("proposal_id")
		table.String("conversation_id").Length(36)
		table.BigInteger("server_id")
		table.String("server_name").Length(64)
		table.String("language").Length(16)
		table.String("operation").Length(255)
		table.Text("start_message")
		table.String("start_anchor").Length(36)
		table.Text("final_message").Nullable()
		table.String("final_anchor").Length(36).Nullable()
		table.String("status").Length(24)
		table.Text("tracking")
		table.BigInteger("failures")
		table.Timestamp("next_poll_at")
		table.Timestamp("deadline")
		table.Timestamps()

		table.Index("status", "next_poll_at")
		table.Index("user_id", "conversation_id")
	}); err != nil {
		return err
	}

	return nil
}
