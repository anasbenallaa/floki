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

type SaveIncome struct {
	ClientID   *int64    `json:"client_id"`
	ClientName *string   `json:"client_name"`
	Amount     int64     `json:"amount"`
	ReceivedOn date.Date `json:"received_on"`
	Note       *string   `json:"note"`
}

func (f *SaveIncome) Rules(r *web.Request) (validation.Rules, error) {
	firstDay := date.Date{Year: models.FirstYear, Month: 1, Day: 1}

	return validation.For(f,
		rule.Field(&f.ClientID, model.Exists[models.Client]().Where("user_id", models.CurrentUser(r).ID)).Label("client"),
		rule.Field(&f.ClientName, rule.When(f.ClientID == nil, rule.Required), rule.Max(255)).Label("client"),
		rule.Field(&f.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
		rule.Field(&f.ReceivedOn,
			rule.Required,
			rule.AfterOrEqual(firstDay),
			rule.Message(rule.BeforeOrEqual(actions.LatestDay(r)), "Add the money once you have it.")).Label("date"),
		rule.Field(&f.Note, rule.Max(255)),
	), nil
}

func (f *SaveIncome) fill(income *models.Income) {
	income.ClientID = f.ClientID
	income.ClientName = f.ClientName
	income.Amount = f.Amount
	income.ReceivedOn = f.ReceivedOn
	income.Note = f.Note

	if f.ClientID != nil {
		income.ClientName = nil
	}
}

func Index(r *web.Request) *web.Response {
	return web.RedirectRoute("income.show", "organization", models.SelfEmployed, "year", date.Now(r).Year())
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

	return inertia.Render("income/Show", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveIncome]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	var income models.Income
	form.fill(&income)

	if err := model.CreateRelated(r, &organization, "incomes", &income); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Income added")

	return redirectTo(income.ReceivedOn)
}

func Update(r *web.Request) *web.Response {
	income, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveIncome]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&income)

	if err := model.Save(r, &income); err != nil {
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

	if err := model.Delete(r, &income); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Income deleted")

	return redirectTo(income.ReceivedOn)
}

func find(r *web.Request) (models.Income, error) {
	return model.Related[models.Income](models.CurrentUser(r), "incomes").FromRoute(r, "income")
}

// redirectTo shows the quarter that a day is in.
func redirectTo(day date.Date) *web.Response {
	return web.RedirectRoute("income.show",
		"organization", models.SelfEmployed, "year", day.Year, "quarter", models.QuarterOf(day))
}
