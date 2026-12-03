package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Password settings"})

	return inertia.Render("settings/Password")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	err = model.CreateRelated(r, models.CurrentUser(r), "alerts", &models.Alert{
		Category:    "Security",
		Title:       "Password changed",
		Description: "If this wasn't you, log out and reset your password.",
		URL:         "/settings/password",
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Password updated.")

	return web.Back()
}
