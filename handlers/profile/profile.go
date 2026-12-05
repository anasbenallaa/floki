package profile

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
	// CurrentPassword is only for a new email address, as someone who took over a session could use it to take over
	// the account.
	CurrentPassword string `json:"current_password"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	emailChanged := f.Email != models.CurrentUser(r).Email

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(models.CurrentUser(r)),
		),
		rule.Field(&f.CurrentPassword, rule.When(emailChanged, rule.Required, auth.CurrentPassword)),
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
	previous := user.MailAddress()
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

		// The old address hears about it too, as it may be the owner who didn't change it...
		err := mail.To(previous).Queue(r, mail.Message{
			Subject: "Your email address was changed",
			Text: fmt.Sprintf("The email address of your %s account was changed to %s.\n\n"+
				"If this wasn't you, reset your password right away.", config.From(r).App.Name, form.Email),
		})
		if err != nil {
			return web.Fail(err)
		}

		err = model.CreateRelated(r, user, "alerts", &models.Alert{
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
