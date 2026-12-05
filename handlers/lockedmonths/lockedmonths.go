package lockedmonths

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Update locks a month that the books are done for, which drafts would leave unfinished.
func Update(r *web.Request) *web.Response {
	first, organization, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if first.After(actions.LatestDay(r)) {
		return web.Abort(http.StatusNotFound)
	}

	hasDrafts, err := model.Related[models.Transaction](&organization, "transactions").
		WhereEq("is_draft", true).
		WhereBetween("date", first, first.AddMonths(1).AddDays(-1)).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if hasDrafts {
		return web.Invalid("month", "Finish or delete the drafts of "+first.Month.String()+" before you lock it.")
	}

	_, _, err = model.FirstOrCreate[models.LockedMonth](r, db.Values{
		"organization_id": organization.ID,
		"year":            first.Year,
		"month":           int(first.Month),
	}, nil)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", first.Month.String()+" locked")

	return redirectTo(first)
}

func Destroy(r *web.Request) *web.Response {
	first, organization, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Related[models.LockedMonth](&organization, "locked_months").
		WhereEq("year", first.Year).WhereEq("month", int(first.Month)).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", first.Month.String()+" unlocked")

	return redirectTo(first)
}

// find returns the first day of the route's month, with the LLC.
func find(r *web.Request) (date.Date, models.Organization, error) {
	year, err := r.PathInt("year")
	if err != nil {
		return date.Date{}, models.Organization{}, err
	}

	month, err := r.PathInt("month")
	if err != nil {
		return date.Date{}, models.Organization{}, err
	}

	if year < models.FirstYear || year > 9999 || month < 1 || month > 12 {
		return date.Date{}, models.Organization{}, web.Errorf(http.StatusNotFound, "There are no books for this month.")
	}

	organization, err := actions.FindOrganization(r, models.LLC)

	return date.Date{Year: int(year), Month: time.Month(month), Day: 1}, organization, err
}

func redirectTo(day date.Date) *web.Response {
	return web.RedirectRoute("income.show",
		"organization", models.LLC, "year", day.Year, "quarter", models.QuarterOf(day))
}
