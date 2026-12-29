package avatars

import (
	"net/http"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// MobileShow serves only the user's own photo.
func MobileShow(r *web.Request) *web.Response {
	path := models.CurrentUser(r).AvatarPath
	if path == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *path)
}
