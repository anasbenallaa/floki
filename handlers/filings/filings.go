package filings

import (
	"net/http"
	"slices"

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

type FileDeadline struct {
	FiledOn date.Date `json:"filed_on"`
}

func (f *FileDeadline) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.FiledOn, actions.PastDay(r, "This day hasn't come yet.")...).Label("date"),
	), nil
}

// Update marks the deadline of a year as filed.
func Update(r *web.Request) *web.Response {
	deadline, year, organization, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FileDeadline]()
	if err != nil {
		return web.Fail(err)
	}

	_, _, err = model.UpdateOrCreate[models.Filing](r,
		db.Values{"organization_id": organization.ID, "deadline": deadline, "year": year},
		db.Values{"filed_on": form.FiledOn},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Marked as filed")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	deadline, year, organization, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Related[models.Filing](&organization, "filings").
		WhereEq("deadline", deadline).WhereEq("year", year).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Marked as not filed")

	return web.Back()
}

// find returns the deadline and year of the route, which have to be after the LLC started having it.
func find(r *web.Request) (models.Deadline, int, models.Organization, error) {
	deadline := models.Deadline(r.PathValue("deadline"))

	year, err := r.PathInt("year")
	if err != nil {
		return deadline, 0, models.Organization{}, err
	}

	organization, err := actions.FindOrganization(r, models.LLC)
	if err != nil {
		return deadline, 0, organization, err
	}

	first, ok := deadline.FirstYear(organization)
	if !slices.Contains(models.Deadlines, deadline) || !ok || int(year) < first || int(year) > actions.LatestDay(r).Year+1 {
		return deadline, 0, organization, web.Errorf(http.StatusNotFound, "There's no such deadline.")
	}

	return deadline, int(year), organization, nil
}
