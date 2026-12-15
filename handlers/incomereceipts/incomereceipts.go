package incomereceipts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Update records what the bank credited for income in euros, on the day it did. It can be called again to correct it.
func Update(r *web.Request) *web.Response {
	income, err := model.Related[models.Income](models.CurrentUser(r), "incomes").FromRoute(r, "income")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.IncomeReceipt]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordReceipt(r, &income, form); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Bank receipt saved")

	return web.RedirectRoute("income.show",
		"organization", models.SelfEmployed, "year", income.ReceivedOn.Year, "quarter", models.QuarterOf(income.ReceivedOn))
}
