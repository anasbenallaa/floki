package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// incomes adds the self-employed income, unless there is some already. Its invoices are numbered in the order of the file.
func incomes(ctx context.Context) error {
	data, err := readData(ctx)
	if err != nil || len(data.Incomes) == 0 {
		return err
	}

	if err := laravel.CallSeeder(ctx, "clients"); err != nil {
		return err
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	hasIncome, err := model.Related[models.Income](&organization, "incomes").Exists(ctx)
	if err != nil || hasIncome {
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

	for _, income := range data.Incomes {
		details := actions.IncomeDetails{
			ClientID:   ids[income.Client],
			ClientName: &income.Client,
			Amount:     income.Amount,
			ReceivedOn: income.ReceivedOn,
			Note:       income.Note,
		}

		if err := actions.AddIncome(ctx, &organization, details, &models.Invoice{}); err != nil {
			return err
		}
	}

	return nil
}
