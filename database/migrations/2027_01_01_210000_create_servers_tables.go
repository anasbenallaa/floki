package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Adds SSH server vault entries and terminal session audit logs. No existing tables change.
func createServersTables(ctx context.Context) error {
	if err := schema.Create(ctx, "servers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("tag").Nullable()
		table.String("host")
		table.BigInteger("port").Default(22)
		table.String("username").Default("root")
		table.String("auth_type")
		table.Text("password").Nullable()
		table.Text("private_key").Nullable()
		table.Text("passphrase").Nullable()
		table.String("host_key_fingerprint").Nullable()
		table.String("host_key_algorithm").Nullable()
		table.Timestamp("host_key_pinned_at").Nullable()
		table.Text("notes").Nullable()
		table.Timestamp("last_connected_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "server_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("server_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("remote_ip").Nullable()
		table.String("status")
		table.String("failure_reason").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable()
		table.BigInteger("duration_seconds").Nullable()
		table.Timestamps()

		table.Index("server_id", "started_at")
		table.Index("user_id", "started_at")
	})
}
