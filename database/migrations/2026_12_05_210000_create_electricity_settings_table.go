package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createElectricitySettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "electricity_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("account_name")
		table.String("meter_number").Nullable()
		table.BigInteger("starting_index")
		table.JSONB("tariff")
		table.Timestamps()
	})
}
