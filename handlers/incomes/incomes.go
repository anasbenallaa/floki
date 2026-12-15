package incomes

import (
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Quarter int `json:"quarter"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Quarter, rule.Between(1, 4)),
	)
}

func Index(r *web.Request) *web.Response {
	return web.RedirectRoute("income.show", "organization", models.SelfEmployed, "year", date.Now(r).Year())
}

// Redirect shows the current year of an organization, so a path without a year isn't taken as an income to change.
func Redirect(r *web.Request) *web.Response {
	kind := models.OrganizationType(r.PathValue("organization"))
	if !slices.Contains(models.OrganizationTypes, kind) {
		return web.Abort(http.StatusNotFound)
	}

	return web.RedirectRoute("income.show", "organization", kind, "year", date.Now(r).Year())
}

func Show(r *web.Request) *web.Response {
	kind := models.OrganizationType(r.PathValue("organization"))
	lastYear := actions.LatestDay(r).Year

	year, err := r.PathInt("year")
	if err != nil {
		return web.Fail(err)
	}

	if !slices.Contains(models.OrganizationTypes, kind) || year < models.FirstYear || year > int64(lastYear) {
		return web.Abort(http.StatusNotFound)
	}

	head.Merge(r, head.Head{Title: "Income"})

	props := inertia.Props{
		"organization": kind,
		"year":         year,
		"firstYear":    models.FirstYear,
		"lastYear":     lastYear,
	}

	if kind == models.SelfEmployed {
		if props["books"], err = readBooks(r, int(year)); err != nil {
			return web.Fail(err)
		}
	}

	if kind == models.LLC {
		if props["ledger"], err = readLedger(r, int(year)); err != nil {
			return web.Fail(err)
		}
		props["rates"] = inertia.Defer(actions.ExchangeRates)
	}

	return inertia.Render("income/Show", props)
}

// Store adds the income with its invoice, which was paid already.
func Store(r *web.Request) *web.Response {
	details, err := r.Validate[actions.InvoiceDetails]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	var invoice models.Invoice
	if err := actions.AddIncome(r, &organization, details, &invoice); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Income added with invoice "+invoice.Number)

	return redirectTo(details.IssuedOn)
}

func Update(r *web.Request) *web.Response {
	income, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if income.Invoice == nil {
		details, err := r.Validate[actions.IncomeDetails]()
		if err != nil {
			return web.Fail(err)
		}

		if err := actions.UpdateBareIncome(r, &income, details); err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "toast", "Income saved")

		return redirectTo(income.ReceivedOn)
	}

	details, err := r.Validate[actions.InvoiceDetails]()
	if err != nil {
		return web.Fail(err)
	}

	invoice := income.Invoice
	invoice.Income = &income

	if err := actions.UpdateIncome(r, invoice, details); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Income saved")

	return redirectTo(income.ReceivedOn)
}

func Destroy(r *web.Request) *web.Response {
	income, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	// Income in euros that the bank didn't credit yet is in no quarter...
	if !income.IsPending() {
		if err := actions.RejectDeclaredQuarter(r, income.OrganizationID, "received_on", income.ReceivedOn); err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Delete(r, &income); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Income deleted")

	return redirectTo(income.ReceivedOn)
}

func find(r *web.Request) (models.Income, error) {
	return model.Related[models.Income](models.CurrentUser(r), "incomes").With("invoice").FromRoute(r, "income")
}

// redirectTo shows the quarter that a day is in.
func redirectTo(day date.Date) *web.Response {
	return web.RedirectRoute("income.show",
		"organization", models.SelfEmployed, "year", day.Year, "quarter", models.QuarterOf(day))
}
