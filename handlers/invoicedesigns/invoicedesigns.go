package invoicedesigns

import (
	"context"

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

type NewInvoiceDesign struct {
	Organization models.OrganizationType `json:"organization"`
	Name         string                  `json:"name"`
	Layout       models.InvoiceLayout    `json:"layout"`
}

func (f *NewInvoiceDesign) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Organization, rule.Required, rule.In(models.OrganizationTypes...)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

type UpdateInvoiceDesign struct {
	Name   validation.Sometimes[string]               `json:"name"`
	Layout validation.Sometimes[models.InvoiceLayout] `json:"layout"`
}

func (f *UpdateInvoiceDesign) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

// organization has what the designs can show about it.
type organization struct {
	Type          models.OrganizationType     `json:"type"`
	Label         string                      `json:"label"`
	LogoPath      *string                     `json:"logo_path"`
	SignaturePath *string                     `json:"signature_path"`
	Details       []models.OrganizationDetail `json:"details"`
	Designs       []models.InvoiceDesign      `json:"designs"`
}

func Index(r *web.Request) *web.Response {
	organizations, err := findOrganizations(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Invoice designs"})

	return inertia.Render("settings/InvoiceDesigns", inertia.Props{"organizations": organizations})
}

func Create(r *web.Request) *web.Response {
	organizations, err := findOrganizations(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Create design"})

	return inertia.Render("settings/NewInvoiceDesign", inertia.Props{"organizations": organizations})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInvoiceDesign]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, form.Organization)
	if err != nil {
		return web.Fail(err)
	}

	hasDesigns, err := model.Related[models.InvoiceDesign](&organization, "invoice_designs").Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	design := models.InvoiceDesign{
		Name:      form.Name,
		IsDefault: !hasDesigns,
		Layout:    db.NewJSON(form.Layout),
	}
	if err := model.CreateRelated(r, &organization, "invoice_designs", &design); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoice-designs.edit", "design", design.ID)
}

func Edit(r *web.Request) *web.Response {
	design, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	organizations, err := findOrganizations(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: design.Name})

	return inertia.Render("invoices/Editor", inertia.Props{
		"design":        design,
		"organizations": organizations,
	})
}

func Update(r *web.Request) *web.Response {
	design, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateInvoiceDesign]()
	if err != nil {
		return web.Fail(err)
	}

	if name, ok := form.Name.Get(); ok {
		design.Name = name
	}
	if layout, ok := form.Layout.Get(); ok {
		design.Layout = db.NewJSON(layout)
	}

	if err := model.Save(r, &design); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Design saved")

	return web.RedirectRoute("invoice-designs.edit", "design", design.ID)
}

func Destroy(r *web.Request) *web.Response {
	design, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteInvoiceDesign(r, &design); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteUnusedInvoiceImages(r, design.Organization); err != nil {
		r.Report(err)
	}

	inertia.Flash(r, "toast", "Design deleted")

	return web.RedirectRoute("invoice-designs.index")
}

func find(r *web.Request) (models.InvoiceDesign, error) {
	return model.Related[models.InvoiceDesign](models.CurrentUser(r), "invoice_designs").
		With("organization").
		FromRoute(r, "design")
}

func findOrganizations(ctx context.Context) ([]organization, error) {
	organizations := make([]organization, len(models.OrganizationTypes))

	for i, kind := range models.OrganizationTypes {
		found, err := actions.FindOrganization(ctx, kind)
		if err != nil {
			return nil, err
		}

		designs, err := model.Related[models.InvoiceDesign](&found, "invoice_designs").
			OrderByDesc("is_default").OrderBy("id").
			Get(ctx)
		if err != nil {
			return nil, err
		}

		organizations[i] = organization{
			Type:          kind,
			Label:         kind.Label(),
			LogoPath:      found.LogoPath,
			SignaturePath: found.SignaturePath,
			Details:       found.Details(),
			Designs:       designs,
		}
	}

	return organizations, nil
}
