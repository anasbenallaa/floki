package profile

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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
