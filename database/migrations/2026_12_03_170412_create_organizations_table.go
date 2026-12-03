package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganizationsTable(ctx context.Context) error {
	return schema.Create(ctx, "organizations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("name").Nullable()
		table.String("address").Nullable()
		table.String("city").Nullable()
		table.String("zip_code").Nullable()
		table.String("logo_path").Nullable()
		table.String("signature_path").Nullable()

		table.String("ice").Nullable()
		table.String("fiscal_id").Nullable()
		table.String("cnss").Nullable()

		table.String("ein").Nullable()
		table.Date("formed_on").Nullable()
		table.String("state").Nullable()
		table.String("fiscal_year_end").Nullable()
		table.String("agent_name").Nullable()
		table.Date("agent_renews_on").Nullable()
		table.Text("agent_address").Nullable()
		table.String("owner_name").Nullable()
		table.String("owner_country").Nullable()
		table.String("owner_tax_id").Nullable()
		table.String("owner_tin").Nullable()
		table.Text("owner_address").Nullable()
		table.Timestamps()

		table.Unique("user_id", "type")
	})
}
