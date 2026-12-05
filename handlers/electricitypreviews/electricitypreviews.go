package electricitypreviews

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Preview is a month that isn't saved, or the changes to one.
type Preview struct {
	actions.ElectricityReading

	StatementID *int64 `json:"statement_id"`
}

// Store calculates a receipt without saving it.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Preview]()
	if err != nil {
		return web.Fail(err)
	}

	var statement models.ElectricityStatement
	if form.StatementID != nil {
		statement, err = model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
			Find(r, *form.StatementID)
		if err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.CalculateElectricity(r, &statement, form.ElectricityReading); err != nil {
		return web.Fail(err)
	}

	return web.JSON(statement.Calculation.V)
}
