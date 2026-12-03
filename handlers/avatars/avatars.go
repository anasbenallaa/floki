package avatars

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const directory = "avatars"

type StoreAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *StoreAvatar) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)).Label("photo"),
	)
}

func Show(r *web.Request) *web.Response {
	return web.DiskFile(storage.From(r), directory+"/"+r.PathValue("avatar"))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Avatar.Store(r, storage.From(r), directory)
	if err != nil {
		return web.Fail(err)
	}

	if err := replace(r, &path); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Photo updated.")

	return web.RedirectRoute("profile.edit")
}

func Destroy(r *web.Request) *web.Response {
	if err := replace(r, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Photo removed.")

	return web.RedirectRoute("profile.edit")
}

func replace(r *web.Request, path *string) error {
	user := models.CurrentUser(r)
	previous := user.AvatarPath

	if err := model.Update(r, user, db.Values{"avatar_path": path}); err != nil {
		return err
	}

	// The photo has changed by now, so a leftover file isn't worth failing the request for...
	if previous != nil {
		if err := storage.Delete(r, *previous); err != nil {
			r.Report(err)
		}
	}

	return nil
}
