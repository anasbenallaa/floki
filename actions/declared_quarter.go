package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

const declaredQuarterMessage = "This quarter is declared. Remove the declaration to add or change income."

// IsDeclaredQuarter is true when the self-employed organization has already declared the quarter that the day is in.
func IsDeclaredQuarter(ctx context.Context, organizationID int64, day date.Date) (bool, error) {
	return model.Query[models.Declaration]().
		WhereEq("organization_id", organizationID).
		WhereEq("year", day.Year).
		WhereEq("quarter", models.QuarterOf(day)).
		Exists(ctx)
}

// RejectDeclaredQuarter fails when any of the days is in a declared quarter, so income of that quarter can't change.
func RejectDeclaredQuarter(ctx context.Context, organizationID int64, field string, days ...date.Date) error {
	for _, day := range days {
		declared, err := IsDeclaredQuarter(ctx, organizationID, day)
		if err != nil {
			return err
		}

		if declared {
			return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{declaredQuarterMessage}}}}
		}
	}

	return nil
}
