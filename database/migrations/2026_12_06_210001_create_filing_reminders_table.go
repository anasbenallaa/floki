package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFilingRemindersTable(ctx context.Context) error {
	return schema.Create(ctx, "filing_reminders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.String("deadline")
		table.Integer("year")
		table.Date("sent_on")

		table.Unique("organization_id", "deadline", "year", "sent_on")
	})
}
