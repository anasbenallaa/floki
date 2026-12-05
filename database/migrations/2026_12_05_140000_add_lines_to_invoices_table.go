package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addLinesToInvoicesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.ForeignID("income_id").Nullable().Change()
		table.ForeignID("client_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("client_name").Nullable()
		table.Date("issued_on").Nullable()
		table.JSONB("lines").Default("[]")
	})
	if err != nil {
		return err
	}

	// Invoices from before were paid, and have one line with what their income says...
	_, err = db.Exec(ctx, `
		update invoices set
			client_id = incomes.client_id,
			client_name = incomes.client_name,
			issued_on = incomes.received_on,
			lines = jsonb_build_array(jsonb_build_object(
				'description', coalesce(incomes.note, 'Prestation de services'),
				'quantity', 1,
				'price', incomes.amount))
		from incomes
		where incomes.id = invoices.income_id`)
	if err != nil {
		return err
	}

	// The designs from before had their titles written out, which can't tell a proforma from an invoice...
	_, err = db.Exec(ctx, `
		update invoice_designs set layout = replace(replace(layout::text,
			'"heading": "Facture"', '"heading": "{{invoice.title}}"'),
			'"text": "Invoice"', '"text": "{{invoice.title}}"')::jsonb`)
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.Date("issued_on").Change()
	})
}
