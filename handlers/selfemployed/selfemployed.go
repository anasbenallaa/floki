package selfemployed

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateSelfEmployed struct {
	actions.OrganizationImages

	Name     string  `json:"name"`
	ICE      *string `json:"ice"`
	FiscalID *string `json:"fiscal_id"`
	CNSS     *string `json:"cnss"`
	Address  *string `json:"address"`
	City     *string `json:"city"`
	ZipCode  *string `json:"zip_code"`
}

func (f *UpdateSelfEmployed) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ICE, rule.Digits(15)).Label("ICE"),
		rule.Field(&f.FiscalID, rule.DigitsBetween(1, 10)).Label("IF"),
		rule.Field(&f.CNSS, rule.DigitsBetween(1, 10)).Label("CNSS"),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.ZipCode, rule.Digits(5)).Label("ZIP code"),
	)
}

func Edit(r *web.Request) *web.Response {
	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Self-employed settings"})

	return inertia.Render("settings/SelfEmployed", inertia.Props{"organization": organization})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSelfEmployed]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateOrganization(r, &organization, form.OrganizationImages, db.Values{
		"name":      form.Name,
		"ice":       form.ICE,
		"fiscal_id": form.FiscalID,
		"cnss":      form.CNSS,
		"address":   form.Address,
		"city":      form.City,
		"zip_code":  form.ZipCode,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Organization updated")

	return web.RedirectRoute("self-employed.edit")
}
