package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorChecksTable(ctx context.Context) error {
	return schema.Create(ctx, "monitor_checks", func(table *schema.Blueprint) {
		table.ID()
		table.String("monitor")
		table.String("status")
		table.Double("response_time").Nullable()
		table.Boolean("changed")
		table.Timestamp("checked_at").Index()

		table.Unique("monitor", "checked_at")
		table.Index("changed", "monitor", "checked_at")
	})
}
