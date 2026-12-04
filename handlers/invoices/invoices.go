package invoices

import (
	"context"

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

// SaveInvoice also has the income that the invoice is for.
type SaveInvoice struct {
	actions.IncomeDetails

	Number          string `json:"number"`
	InvoiceDesignID *int64 `json:"invoice_design_id"`

	organizationID int64
	invoice        *models.Invoice
}

func (f *SaveInvoice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number,
			rule.Required,
			rule.Max(30),
			model.Unique[models.Invoice]().
				Where("organization_id", f.organizationID).
				Ignore(f.invoice).
				Message("Another invoice has this number.")),
		rule.Field(&f.InvoiceDesignID,
			model.Exists[models.InvoiceDesign]().Where("organization_id", f.organizationID)).Label("design"),
	)
}

// invoice comes with the income that it's for.
type invoice struct {
	models.Invoice
	Customer   models.Customer `json:"customer"`
	ClientID   *int64          `json:"client_id"`
	Amount     int64           `json:"amount"`
	ReceivedOn date.Date       `json:"received_on"`
	Note       *string         `json:"note"`
}

func withIncome(i models.Invoice) invoice {
	return invoice{
		Invoice:    i,
		Customer:   i.Customer(),
		ClientID:   i.Income.ClientID,
		Amount:     i.Income.Amount,
		ReceivedOn: i.Income.ReceivedOn,
		Note:       i.Income.Note,
	}
}

// client is one to choose from.
type client struct {
	ID int64 `json:"id"`
	models.Customer
}

func Index(r *web.Request) *web.Response {
	found, err := model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		With("income.client").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invoices := make([]invoice, len(found))
	for i := range found {
		invoices[i] = withIncome(found[i])
	}

	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	described, err := actions.DescribeForInvoices(r, &organization)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Invoices"})

	return inertia.Render("invoices/Index", inertia.Props{"invoices": invoices, "organization": described})
}

func Create(r *web.Request) *web.Response {
	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	props, err := choices(r, &organization)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "New invoice"})

	return inertia.Render("invoices/Create", props)
}

func Store(r *web.Request) *web.Response {
	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return web.Fail(err)
	}

	form := SaveInvoice{organizationID: organization.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	invoice := models.Invoice{Number: form.Number, InvoiceDesignID: form.InvoiceDesignID}
	if err := actions.AddIncome(r, &organization, form.IncomeDetails, &invoice); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invoice created")

	return web.RedirectRoute("invoices.edit", "invoice", invoice.ID)
}

func Edit(r *web.Request) *web.Response {
	invoice, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	props, err := choices(r, invoice.Organization)
	if err != nil {
		return web.Fail(err)
	}

	props["invoice"] = withIncome(invoice)

	head.Merge(r, head.Head{Title: "Invoice " + invoice.Number})

	return inertia.Render("invoices/Edit", props)
}

func Update(r *web.Request) *web.Response {
	invoice, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form := SaveInvoice{organizationID: invoice.OrganizationID, invoice: &invoice}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	invoice.Number = form.Number
	invoice.InvoiceDesignID = form.InvoiceDesignID

	if err := actions.UpdateInvoice(r, &invoice, form.IncomeDetails); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invoice saved")

	return web.RedirectRoute("invoices.edit", "invoice", invoice.ID)
}

// Destroy deletes the income, which takes its invoice along.
func Destroy(r *web.Request) *web.Response {
	invoice, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, invoice.Income); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invoice deleted")

	return web.RedirectRoute("invoices.index")
}

func find(r *web.Request) (models.Invoice, error) {
	return model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		With("organization", "income.client").
		FromRoute(r, "invoice")
}

// choices are the props that every invoice can be filled in with.
func choices(ctx context.Context, organization *models.Organization) (inertia.Props, error) {
	described, err := actions.DescribeForInvoices(ctx, organization)
	if err != nil {
		return nil, err
	}

	numbers, err := actions.FindInvoiceNumbers(ctx, organization)
	if err != nil {
		return nil, err
	}

	saved, err := model.Related[models.Client](models.CurrentUser(ctx), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	clients := make([]client, len(saved))
	for i, c := range saved {
		clients[i] = client{ID: c.ID, Customer: c.Customer()}
	}

	return inertia.Props{"organization": described, "numbers": numbers, "clients": clients}, nil
}
