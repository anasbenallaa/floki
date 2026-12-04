package invoiceimages

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewImage struct {
	Image *web.Upload `json:"image"`
}

func (f *NewImage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Image, rule.Max(10240)),
	)
}

func Show(r *web.Request) *web.Response {
	organization, err := model.Related[models.Organization](models.CurrentUser(r), "organizations").FromRoute(r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r), organization.InvoiceDirectory()+"/"+r.PathValue("image"))
}

// Store only keeps the file. The editor puts its path in the layout, which is saved later on.
func Store(r *web.Request) *web.Response {
	design, err := model.Related[models.InvoiceDesign](models.CurrentUser(r), "invoice_designs").
		With("organization").
		FromRoute(r, "design")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewImage]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.From(r), design.Organization.InvoiceDirectory())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"path": path}).WithStatus(http.StatusCreated)
}
