package passkeyunlocks

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/vaultunlocks"
	"app/models"
)

type UnlockVault struct {
	Passkey string `json:"passkey"`
}

func (f *UnlockVault) Rules() validation.Rules {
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
	form, err := r.Validate[UnlockVault]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.VerifyPasskey(r, form.Passkey)
	if err != nil {
		return web.Fail(err)
	}
	if user.ID != models.CurrentUser(r).ID {
		return web.Fail(actions.InvalidPasskey("That passkey belongs to another account."))
	}

	vaultunlocks.Unlock(r)

	return web.Back()
}
