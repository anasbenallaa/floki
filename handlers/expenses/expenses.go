package expenses

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const firstYear = 2026

type UpdateExpenses struct {
	Lines []models.ExpenseLine `json:"lines"`
}

func (f *UpdateExpenses) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Lines, rule.Present, rule.Max(200)),
	)
}

func Index(r *web.Request) *web.Response {
	return web.RedirectRoute("expenses.edit", "organization", models.SelfEmployed, "year", date.Now(r).Year())
}

func Edit(r *web.Request) *web.Response {
	organization, year, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	// A year that's still empty gets the last one before it, as it can start with the same lines...
	sheets, err := model.Related[models.ExpenseSheet](&organization, "expense_sheets").
		Where("year", "<=", year).
		WhereRaw("lines <> '[]'").
		OrderByDesc("year").
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var latest *models.ExpenseSheet
	if len(sheets) > 0 {
		latest = &sheets[0]
	}

	head.Merge(r, head.Head{Title: "Expenses"})

	return inertia.Render("expenses/Edit", inertia.Props{
		"organization": organization.Type,
		"year":         year,
		"firstYear":    firstYear,
		"lastYear":     lastYear(r),
		"latest":       latest,
	})
}

func Update(r *web.Request) *web.Response {
	organization, year, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateExpenses]()
	if err != nil {
		return web.Fail(err)
	}

	_, _, err = model.UpdateOrCreate[models.ExpenseSheet](r,
		db.Values{"organization_id": organization.ID, "year": year},
		db.Values{"lines": db.NewJSON(append([]models.ExpenseLine{}, form.Lines...))},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Expenses saved")

	return web.RedirectRoute("expenses.edit", "organization", organization.Type, "year", year)
}

// find returns the organization and the year of the sheet, which may not exist yet.
func find(r *web.Request) (organization models.Organization, year int64, err error) {
	kind := models.OrganizationType(r.PathValue("organization"))

	year, err = r.PathInt("year")
	if err != nil {
		return organization, year, err
	}

	if !slices.Contains(models.OrganizationTypes, kind) || year < firstYear || year > int64(lastYear(r)) {
		return organization, year, &web.Error{Status: http.StatusNotFound}
	}

	organization, err = actions.FindOrganization(r, kind)

	return organization, year, err
}

// lastYear is the next one, so it can be planned.
func lastYear(ctx context.Context) int {
	return date.Now(ctx).Year() + 1
}
