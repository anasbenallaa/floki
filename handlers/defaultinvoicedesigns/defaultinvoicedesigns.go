package defaultinvoicedesigns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	design, err := model.Related[models.InvoiceDesign](models.CurrentUser(r), "invoice_designs").FromRoute(r, "design")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MakeInvoiceDesignDefault(r, &design); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", design.Name+" is the default now")

	return web.RedirectRoute("invoice-designs.edit", "design", design.ID)
}
