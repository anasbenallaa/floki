package organizationfiles

import (
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	organization, err := model.Related[models.Organization](models.CurrentUser(r), "organizations").FromRoute(r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r), organization.Directory()+"/"+r.PathValue("file"))
}
