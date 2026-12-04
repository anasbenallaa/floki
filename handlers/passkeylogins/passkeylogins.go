package passkeylogins

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type Login struct {
	Passkey  string `json:"passkey"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Passkey, rule.Required))
}

// Create returns the options that the browser needs to ask for a passkey.
func Create(r *web.Request) *web.Response {
	options, err := actions.AskForPasskey(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.VerifyPasskey(r, form.Passkey)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
