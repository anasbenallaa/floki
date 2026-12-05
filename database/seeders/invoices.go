package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// invoices adds the self-employed invoices, which were all paid, with their income. One with the number of an invoice
// that's there already changes it instead, so the file can correct them.
func invoices(ctx context.Context) error {
	data, err := readData(ctx)
	if err != nil || len(data.Invoices) == 0 {
		return err
	}

	if err := laravel.CallSeeder(ctx, "clients"); err != nil {
		return err
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	saved, err := model.Query[models.Client]().WhereEq("user_id", organization.UserID).Get(ctx)
	if err != nil {
		return err
	}

	ids := map[string]*int64{}
	for i := range saved {
		ids[saved[i].Name] = &saved[i].ID
	}

	for _, seeded := range data.Invoices {
		details := actions.InvoiceDetails{
			ClientID:   ids[seeded.Client],
			ClientName: &seeded.Client,
			IssuedOn:   seeded.IssuedOn,
			Lines:      seeded.Lines,
		}

		invoice, err := model.Related[models.Invoice](&organization, "invoices").
			With("income").
			WhereEq("number", seeded.Number).
			First(ctx)
		switch {
		case db.IsNotFound(err):
			err = actions.AddIncome(ctx, &organization, details, &models.Invoice{Number: seeded.Number})
		case err == nil:
			err = actions.UpdateInvoice(ctx, &invoice, details)
		}
		if err != nil {
			return err
		}
	}

	return nil
}
