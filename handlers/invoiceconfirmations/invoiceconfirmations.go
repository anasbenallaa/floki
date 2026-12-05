package invoiceconfirmations

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Confirmation is for a proforma that the client paid.
type Confirmation struct {
	PaidOn date.Date `json:"paid_on"`
}

func (c *Confirmation) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(c,
		rule.Field(&c.PaidOn, actions.PastDay(r, "Confirm it once you have the money.")...).Label("date"),
	), nil
}

// Store makes the proforma into an invoice. One that was confirmed already isn't found.
func Store(r *web.Request) *web.Response {
	invoice, err := model.Related[models.Invoice](models.CurrentUser(r), "invoices").
		WhereNull("income_id").
		FromRoute(r, "invoice")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ConfirmInvoice(r, &invoice, form.PaidOn); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Confirmed as invoice "+invoice.Number)

	return web.RedirectRoute("invoices.edit", "invoice", invoice.ID)
}
