package invoices

import (
	"context"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// SaveInvoice also has how the invoice is numbered and designed.
type SaveInvoice struct {
	actions.InvoiceDetails

	Number string `json:"number"`
	// Note is only written on the invoices that the user wants it on.
	Note            validation.Sometimes[*string] `json:"note"`
	InvoiceDesignID *int64                        `json:"invoice_design_id"`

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
		rule.Field(&f.Note, rule.Max(2000)),
	)
}

// invoice has who it's for, what it comes to, and whether it was paid.
type invoice struct {
	models.Invoice
	Customer models.Customer `json:"customer"`
	Proforma bool            `json:"proforma"`
	Total    int64           `json:"total"`
	// Locked is set on the edit page when its income is in a declared quarter.
	Locked bool `json:"locked"`
}

// described needs the client to be loaded.
func described(i models.Invoice) invoice {
	return invoice{Invoice: i, Customer: i.Customer(), Proforma: i.IsProforma(), Total: i.Total()}
}

// client is one to choose from.
type client struct {
	ID int64 `json:"id"`
	models.Customer
}

func Index(r *web.Request) *web.Response {
	found, err := model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		With("client").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invoices := make([]invoice, len(found))
	for i := range found {
		invoices[i] = described(found[i])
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

	head.Merge(r, head.Head{Title: "New proforma"})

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

	invoice := models.Invoice{Number: form.Number, InvoiceDesignID: form.InvoiceDesignID, Note: noteOf(form.Note.Value)}
	if err := actions.AddProforma(r, &organization, form.InvoiceDetails, &invoice); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Proforma created")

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

	page := described(invoice)
	if invoice.Income != nil && !invoice.Income.IsPending() {
		locked, err := actions.IsDeclaredQuarter(r, invoice.OrganizationID, invoice.Income.ReceivedOn)
		if err != nil {
			return web.Fail(err)
		}
		page.Locked = locked
	}
	props["invoice"] = page

	head.Merge(r, head.Head{Title: kindOf(invoice) + " " + invoice.Number})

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

	// A paid invoice that moves to another year gets the next number of that year, as each year counts its own,
	// unless the user wrote a number...
	renumber := invoice.Income != nil && form.Number == invoice.Number

	invoice.Number = form.Number
	invoice.InvoiceDesignID = form.InvoiceDesignID
	// A request that doesn't send the note, like one from before there was one, leaves it as it is...
	if note, sent := form.Note.Get(); sent {
		invoice.Note = noteOf(note)
	}

	update := actions.UpdateInvoice
	if renumber {
		update = actions.UpdateIncome
	}

	if err := update(r, &invoice, form.InvoiceDetails); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", kindOf(invoice)+" saved")

	return web.RedirectRoute("invoices.edit", "invoice", invoice.ID)
}

// Destroy deletes the income of a paid invoice, which takes the invoice along.
func Destroy(r *web.Request) *web.Response {
	invoice, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if invoice.Income != nil {
		if !invoice.Income.IsPending() {
			if err := actions.RejectDeclaredQuarter(r, invoice.OrganizationID, "issued_on", invoice.Income.ReceivedOn); err != nil {
				return web.Fail(err)
			}
		}

		err = model.Delete(r, invoice.Income)
	} else {
		err = model.Delete(r, &invoice)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", kindOf(invoice)+" deleted")

	return web.RedirectRoute("invoices.index")
}

func find(r *web.Request) (models.Invoice, error) {
	return model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		With("organization", "income", "client").
		FromRoute(r, "invoice")
}

// noteOf keeps an empty note as nothing, so the invoice stays as one without a note.
func noteOf(note *string) *string {
	if note == nil {
		return nil
	}

	if trimmed := strings.TrimSpace(*note); trimmed != "" {
		return &trimmed
	}

	return nil
}

func kindOf(invoice models.Invoice) string {
	if invoice.IsProforma() {
		return "Proforma"
	}

	return "Invoice"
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
