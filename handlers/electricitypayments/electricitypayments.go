package electricitypayments

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Payment struct {
	PaidOn date.Date `json:"paid_on"`
}

func (p *Payment) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(p,
		rule.Field(&p.PaidOn, actions.PastDay(r, "Mark it paid once you have the money.")...).Label("date"),
	), nil
}

// Update marks a receipt as paid, whether it's confirmed or not.
func Update(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Payment]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &statement, map[string]any{"paid_on": form.PaidOn}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Marked as paid")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &statement, map[string]any{"paid_on": nil}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Marked as unpaid")

	return web.Back()
}

func find(r *web.Request) (models.ElectricityStatement, error) {
	return model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
		FromRoute(r, "statement")
}
