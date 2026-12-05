package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createElectricityStatementsTable(ctx context.Context) error {
	return schema.Create(ctx, "electricity_statements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.Integer("month")
		table.String("status")
		table.String("account_name")
		table.String("meter_number").Nullable()
		table.BigInteger("previous_index")
		table.BigInteger("current_index")
		table.BigInteger("household")
		table.Date("previous_read_on")
		table.Date("read_on")
		table.JSONB("extras").Default("[]")
		table.Text("notes").Nullable()
		table.BigInteger("total")
		table.JSONB("calculation")
		table.Date("paid_on").Nullable()
		table.Timestamp("confirmed_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "year", "month")
	})
}
