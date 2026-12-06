package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// LoanExpenses returns what the user's loans add to the expenses of every month in a year.
func LoanExpenses(ctx context.Context, year int) (map[models.LoanType][]int64, error) {
	loans, err := model.Related[models.Loan](models.CurrentUser(ctx), "loans").With("payments").Get(ctx)
	if err != nil {
		return nil, err
	}

	expenses := map[models.LoanType][]int64{models.Lent: make([]int64, 12), models.Borrowed: make([]int64, 12)}
	for _, loan := range loans {
		for month, amount := range loan.ExpensesIn(year) {
			expenses[loan.Type][month] += amount
		}
	}

	return expenses, nil
}
