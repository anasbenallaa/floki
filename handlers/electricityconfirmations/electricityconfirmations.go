package electricityconfirmations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store locks a receipt as it was last saved.
func Store(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	actions.ConfirmElectricity(r, &statement)

	if err := model.Save(r, &statement); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Receipt confirmed")

	return web.Back()
}

// Destroy reopens a receipt, so it can be changed again.
func Destroy(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	statement.Status = models.DraftElectricity
	statement.ConfirmedAt = nil

	if err := model.Save(r, &statement); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Receipt reopened")

	return web.Back()
}

func find(r *web.Request) (models.ElectricityStatement, error) {
	return model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
		FromRoute(r, "statement")
}
