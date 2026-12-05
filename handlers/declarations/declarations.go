package declarations

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// SaveDeclaration keeps the papers that were saved before, unless it has new ones.
type SaveDeclaration struct {
	DeclaredOn    date.Date   `json:"declared_on"`
	Proof         *web.Upload `json:"proof"`
	PaymentNotice *web.Upload `json:"payment_notice"`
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
		rule.Field(&f.Proof, rule.Mimes("pdf", "jpg", "png", "webp"), rule.Max(10240)).Label("declaration"),
		rule.Field(&f.PaymentNotice, rule.Mimes("pdf", "jpg", "png", "webp"), rule.Max(10240)).Label("payment notice"),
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

	previous, err := declarationOf(r, &organization, year, quarter)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	values := db.Values{"revenue": revenue, "declared_on": form.DeclaredOn}
	var replaced []*string

	papers := []struct {
		column   string
		upload   *web.Upload
		previous *string
	}{
		{"proof_path", form.Proof, previous.ProofPath},
		{"payment_notice_path", form.PaymentNotice, previous.PaymentNoticePath},
	}
	for _, paper := range papers {
		if paper.upload == nil {
			continue
		}

		path, err := paper.upload.Store(r, storage.From(r), organization.Directory()+"/declarations")
		if err != nil {
			return web.Fail(err)
		}

		values[paper.column] = path
		replaced = append(replaced, paper.previous)
	}

	_, _, err = model.UpdateOrCreate[models.Declaration](r,
		db.Values{"organization_id": organization.ID, "year": year, "quarter": quarter.Number},
		values,
	)
	if err != nil {
		return web.Fail(err)
	}

	deletePapers(r, replaced...)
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

	declaration, err := declarationOf(r, &organization, year, quarter)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &declaration); err != nil {
		return web.Fail(err)
	}

	deletePapers(r, declaration.ProofPath, declaration.PaymentNoticePath)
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

func declarationOf(r *web.Request, organization *models.Organization, year int, quarter models.Quarter) (models.Declaration, error) {
	return model.Related[models.Declaration](organization, "declarations").
		WhereEq("year", year).
		WhereEq("quarter", quarter.Number).
		First(r)
}

// deletePapers runs once the declaration has changed, so a leftover file isn't worth failing for...
func deletePapers(r *web.Request, paths ...*string) {
	for _, path := range paths {
		if path == nil {
			continue
		}

		if err := storage.Delete(r, *path); err != nil {
			r.Report(err)
		}
	}
}

func redirectTo(year int, quarter models.Quarter) *web.Response {
	return web.RedirectRoute("income.show",
		"organization", models.SelfEmployed, "year", year, "quarter", quarter.Number)
}
