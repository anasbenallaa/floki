package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// loans adds the credits and debts with their payments, unless there are some already.
func loans(ctx context.Context) error {
	data, err := readData(ctx)
	if err != nil || len(data.Loans) == 0 {
		return err
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	hasLoans, err := model.Related[models.Loan](&organization, "loans").Exists(ctx)
	if err != nil || hasLoans {
		return err
	}

	for _, loan := range data.Loans {
		payments := loan.Payments

		if err := model.CreateRelated(ctx, &organization, "loans", &loan); err != nil {
			return err
		}

		for _, payment := range payments {
			if err := model.CreateRelated(ctx, &loan, "payments", &payment); err != nil {
				return err
			}
		}
	}

	return nil
}
