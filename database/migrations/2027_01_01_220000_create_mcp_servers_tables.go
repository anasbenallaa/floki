package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds remote MCP server connections for the AI assistant and their call audit log. No existing tables change.
func createMCPServersTables(ctx context.Context) error {
	if err := schema.Create(ctx, "mcp_servers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("server_id").Nullable().Constrained().NullOnDelete()
		table.String("name").Length(64)
		table.String("url").Length(512)
		table.String("auth_header").Length(64).Default("Authorization")
		table.Text("auth_token").Nullable()
		table.Text("description").Nullable()
		table.Boolean("enabled").Default(true)
		table.Timestamp("last_tested_at").Nullable()
		table.Boolean("last_test_ok").Nullable()
		table.Text("last_test_error").Nullable()
		table.BigInteger("last_tool_count").Nullable()
		table.Timestamps()

		table.Unique("user_id", "name")
		table.Index("user_id", "enabled")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "mcp_audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("mcp_server_id").Nullable().Constrained().NullOnDelete()
		table.String("server_name").Length(64)
		table.String("tool_name").Length(128)
		table.String("access").Length(16)
		table.String("status").Length(24)
		table.Text("error_message").Nullable()
		table.BigInteger("duration_ms").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
		table.Index("mcp_server_id", "created_at")
	})
}
