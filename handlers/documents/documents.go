package documents

import (
	"cmp"
	"mime"
	"net/http"
	"path"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewDocument struct {
	Type  models.DocumentType `json:"type"`
	Year  *int                `json:"year"`
	Title string              `json:"title"`
	File  *web.Upload         `json:"file"`
}

func (f *NewDocument) Rules(r *web.Request) (validation.Rules, error) {
	kind := models.OrganizationType(r.PathValue("organization"))

	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.DocumentTypesOf(kind)...)),
		rule.Field(&f.Year, rule.Between(1900, 2100)),
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.File, rule.Required, rule.Mimes("pdf", "jpg", "png", "webp"), rule.Max(10240)),
	), nil
}

func Show(r *web.Request) *web.Response {
	document, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	// The stored name is random, and browsers save and title the file with this one...
	name := document.Title + path.Ext(document.Path)
	response := web.DiskFile(storage.From(r), document.Path)
	response.Header.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name}))

	return response
}

func Store(r *web.Request) *web.Response {
	kind, err := kindOf(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewDocument]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, kind)
	if err != nil {
		return web.Fail(err)
	}

	stored, err := form.File.Store(r, storage.From(r), organization.Directory()+"/documents")
	if err != nil {
		return web.Fail(err)
	}

	err = model.CreateRelated(r, &organization, "documents", &models.Document{
		Type:  form.Type,
		Title: cmp.Or(form.Title, form.Type.Label()),
		Year:  form.Year,
		Path:  stored,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Document added")

	return web.Redirect("/settings/" + string(kind))
}

func Destroy(r *web.Request) *web.Response {
	document, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &document); err != nil {
		return web.Fail(err)
	}

	if err := storage.Delete(r, document.Path); err != nil {
		r.Report(err)
	}

	inertia.Flash(r, "toast", "Document deleted")

	return web.Redirect("/settings/" + string(document.Organization.Type))
}

func find(r *web.Request) (models.Document, error) {
	kind, err := kindOf(r)
	if err != nil {
		return models.Document{}, err
	}

	organization, err := actions.FindOrganization(r, kind)
	if err != nil {
		return models.Document{}, err
	}

	document, err := model.Related[models.Document](&organization, "documents").FromRoute(r, "document")
	if err != nil {
		return document, err
	}

	document.Organization = &organization

	return document, nil
}

func kindOf(r *web.Request) (models.OrganizationType, error) {
	kind := models.OrganizationType(r.PathValue("organization"))
	if !slices.Contains(models.OrganizationTypes, kind) {
		return kind, web.Errorf(http.StatusNotFound, "There's no such organization.")
	}

	return kind, nil
}
