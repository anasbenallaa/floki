package seeders

import (
	"context"
	"crypto/rand"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
)

// expenses fills in the year of the data, and leaves one that already has lines alone.
func expenses(ctx context.Context) error {
	data, err := readData(ctx)
	if err != nil || len(data.Expenses.Lines) == 0 {
		return err
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	isFilled, err := model.Related[models.ExpenseSheet](&organization, "expense_sheets").
		WhereEq("year", data.Expenses.Year).
		WhereRaw("lines <> '[]'").
		Exists(ctx)
	if err != nil || isFilled {
		return err
	}

	lines := data.Expenses.Lines
	for i := range lines {
		lines[i].ID = rand.Text()

		invalid, err := validation.Validate(ctx, &lines[i])
		if err != nil {
			return err
		}
		if len(invalid) > 0 {
			return fmt.Errorf("expense %q: %v", lines[i].Name, invalid)
		}
	}

	_, _, err = model.UpdateOrCreate[models.ExpenseSheet](ctx,
		db.Values{"organization_id": organization.ID, "year": data.Expenses.Year},
		db.Values{"lines": db.NewJSON(lines)},
	)

	return err
}
