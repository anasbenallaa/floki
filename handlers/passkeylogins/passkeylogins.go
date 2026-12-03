package passkeylogins

import (
	"errors"
	"log/slog"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const challengeKey = "passkey_login"

var errClonedPasskey = errors.New("the passkey's use counter went backwards, so it may have been copied")

type Login struct {
	Passkey  string `json:"passkey"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Passkey, rule.Required))
}

// Create returns the options that the browser needs to ask for a passkey.
func Create(r *web.Request) *web.Response {
	relyingParty, err := services.From(r).WebAuthn()
	if err != nil {
		return web.Fail(err)
	}

	options, challenge, err := relyingParty.BeginDiscoverableLogin()
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put(challengeKey, *challenge)

	return web.JSON(options.Response)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	challenge, ok := r.Session().Pull[webauthn.SessionData](challengeKey)
	if !ok {
		return web.Invalid("passkey", "That took too long. Please try again.")
	}

	response, err := protocol.ParseCredentialRequestResponseBytes([]byte(form.Passkey))
	if err != nil {
		return reject(r, err)
	}

	passkey, err := model.Query[models.Passkey]().With("user").WhereEq("credential_id", []byte(response.RawID)).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("passkey", "That passkey isn't linked to an account. It may have been removed.")
	}
	if err != nil {
		return web.Fail(err)
	}

	relyingParty, err := services.From(r).WebAuthn()
	if err != nil {
		return web.Fail(err)
	}

	user := passkey.User
	user.Passkeys = []models.Passkey{passkey}

	credential, err := relyingParty.ValidateDiscoverableLogin(func(_, _ []byte) (webauthn.User, error) {
		return user, nil
	}, challenge, response)
	if err != nil {
		return reject(r, err)
	}
	if credential.Authenticator.CloneWarning {
		return reject(r, errClonedPasskey)
	}

	err = model.Update(r, &passkey, db.Values{"credential": *credential, "last_used_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func reject(r *web.Request, err error) *web.Response {
	details := ""
	if rejected, ok := errors.AsType[*protocol.Error](err); ok {
		details = rejected.DevInfo
	}

	slog.WarnContext(r, "A passkey login was rejected.", "error", err, "details", details)

	return web.Invalid("passkey", "We couldn't verify that passkey. Please try again.")
}
