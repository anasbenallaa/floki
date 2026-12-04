package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createInvoicesTable(ctx context.Context) error {
	err := schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Constrained().CascadeOnDelete()
		table.ForeignID("income_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("invoice_design_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("number")
		table.JSONB("saved_customer").Nullable()
		table.Timestamps()

		table.Unique("organization_id", "number")
	})
	if err != nil {
		return err
	}

	// Income from before gets its invoices in the order of its days...
	_, err = db.Exec(ctx, `
		insert into invoices (organization_id, income_id, number, created_at, updated_at)
		select
			organization_id,
			id,
			extract(year from received_on) || lpad(
				row_number() over (
					partition by organization_id, extract(year from received_on) order by received_on, id
				)::text, 3, '0'),
			now(),
			now()
		from incomes`)

	return err
}
