package declarations

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SaveDeclaration struct {
	DeclaredOn date.Date `json:"declared_on"`
}

func (f *SaveDeclaration) Rules(r *web.Request) (validation.Rules, error) {
	_, quarter, err := find(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.DeclaredOn,
			rule.Required,
			rule.Message(rule.After(quarter.EndsOn), "The quarter only ends on "+quarter.EndsOn.Format("Jan 2, 2006")+"."),
			rule.Message(rule.BeforeOrEqual(actions.LatestDay(r)), "This day is still to come.")).Label("date"),
	), nil
}

// Update keeps the revenue that was declared, so it shows if the income changes later.
func Update(r *web.Request) *web.Response {
	year, quarter, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveDeclaration]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	revenue, err := model.Related[models.Income](&organization, "incomes").
		WhereBetween("received_on", quarter.StartsOn, quarter.EndsOn).
		Sum[int64](r, "amount")
	if err != nil {
		return web.Fail(err)
	}

	_, _, err = model.UpdateOrCreate[models.Declaration](r,
		db.Values{"organization_id": organization.ID, "year": year, "quarter": quarter.Number},
		db.Values{"revenue": revenue, "declared_on": form.DeclaredOn},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Declaration saved")

	return redirectTo(year, quarter)
}

func Destroy(r *web.Request) *web.Response {
	year, quarter, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Related[models.Declaration](&organization, "declarations").
		WhereEq("year", year).
		WhereEq("quarter", quarter.Number).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Declaration removed")

	return redirectTo(year, quarter)
}

// find returns the quarter without its revenue.
func find(r *web.Request) (year int, quarter models.Quarter, err error) {
	y, err := r.PathInt("year")
	if err != nil {
		return year, quarter, err
	}

	number, err := r.PathInt("quarter")
	if err != nil {
		return year, quarter, err
	}

	if y < models.FirstYear || y > int64(actions.LatestDay(r).Year) || number < 1 || number > 4 {
		return year, quarter, &web.Error{Status: http.StatusNotFound}
	}

	return int(y), models.NewQuarter(int(y), int(number), 0), nil
}

func redirectTo(year int, quarter models.Quarter) *web.Response {
	return web.RedirectRoute("income.show",
		"organization", models.SelfEmployed, "year", year, "quarter", quarter.Number)
}
