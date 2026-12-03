package profile

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(models.CurrentUser(r)),
		),
	), nil
}

type DeleteProfile struct {
	Password string `json:"password"`
}

func (f *DeleteProfile) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Profile settings"})

	return inertia.Render("settings/Profile")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	values := db.Values{"name": form.Name, "email": form.Email}

	emailChanged := form.Email != user.Email
	if emailChanged {
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}

		err := model.CreateRelated(r, user, "alerts", &models.Alert{
			Category:    "Account",
			Title:       "Email changed",
			Description: fmt.Sprintf("Your account now uses %s. Verify it with the link we sent there.", form.Email),
			URL:         "/settings/profile",
		})
		if err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Profile updated")

	return web.RedirectRoute("profile.edit")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteProfile](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	organizations, err := model.Related[models.Organization](user, "organizations").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	if user.AvatarPath != nil {
		if err := storage.Delete(r, *user.AvatarPath); err != nil {
			r.Report(err)
		}
	}

	for _, organization := range organizations {
		if err := storage.DeleteDirectory(r, organization.Directory()); err != nil {
			r.Report(err)
		}
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
