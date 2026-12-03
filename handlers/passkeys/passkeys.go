package passkeys

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const registrationKey = "passkey_registration"

type registration struct {
	Name      string               `json:"name"`
	Challenge webauthn.SessionData `json:"challenge"`
}

type StartPasskey struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *StartPasskey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

type NewPasskey struct {
	Passkey string `json:"passkey"`
}

func (f *NewPasskey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Passkey, rule.Required))
}

type RemovePasskey struct {
	Password string `json:"password"`
}

func (f *RemovePasskey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

type listedPasskey struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Added    string  `json:"added"`
	LastUsed *string `json:"last_used"`
}

func Index(r *web.Request) *web.Response {
	passkeys, err := model.Related[models.Passkey](models.CurrentUser(r), "passkeys").Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Passkey settings"})

	return inertia.Render("settings/Passkeys", inertia.Props{"passkeys": list(r, passkeys)})
}

// Create returns the options that the browser needs to make a passkey.
func Create(r *web.Request) *web.Response {
	form, err := r.Validate[StartPasskey]()
	if err != nil {
		return web.Fail(err)
	}

	relyingParty, err := services.From(r).WebAuthn()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := model.Load(r, user, "passkeys"); err != nil {
		return web.Fail(err)
	}

	existing := webauthn.Credentials(user.WebAuthnCredentials()).CredentialDescriptors()

	options, challenge, err := relyingParty.BeginRegistration(user, webauthn.WithExclusions(existing))
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put(registrationKey, registration{Name: form.Name, Challenge: *challenge})

	return web.JSON(options.Response)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPasskey]()
	if err != nil {
		return web.Fail(err)
	}

	started, ok := r.Session().Pull[registration](registrationKey)
	if !ok {
		return web.Invalid("passkey", "That took too long. Please try again.")
	}

	relyingParty, err := services.From(r).WebAuthn()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	credential, err := verify(relyingParty, user, started.Challenge, form.Passkey)
	if err != nil {
		return reject(r, err)
	}

	passkey := models.Passkey{
		Name:         started.Name,
		CredentialID: credential.ID,
		Credential:   crypt.NewEncrypted(*credential),
	}

	err = model.CreateRelated(r, user, "passkeys", &passkey)
	if db.IsUniqueViolation(err) {
		return web.Invalid("passkey", "That passkey has already been added.")
	}
	if err != nil {
		return web.Fail(err)
	}

	err = model.CreateRelated(r, user, "alerts", &models.Alert{
		Category:    "Security",
		Title:       "Passkey added",
		Description: fmt.Sprintf(`"%s" can now log in to your account. If this wasn't you, remove it.`, passkey.Name),
		URL:         "/settings/passkeys",
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Passkey added")

	return web.RedirectRoute("passkeys.index")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	passkey, err := model.Related[models.Passkey](user, "passkeys").FromRoute(r, "passkey")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := r.Validate[RemovePasskey](); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &passkey); err != nil {
		return web.Fail(err)
	}

	err = model.CreateRelated(r, user, "alerts", &models.Alert{
		Category:    "Security",
		Title:       "Passkey removed",
		Description: fmt.Sprintf(`"%s" can no longer log in to your account.`, passkey.Name),
		URL:         "/settings/passkeys",
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Passkey removed")

	return web.RedirectRoute("passkeys.index")
}

func list(ctx context.Context, passkeys []models.Passkey) []listedPasskey {
	listed := make([]listedPasskey, len(passkeys))
	for i, passkey := range passkeys {
		listed[i] = listedPasskey{
			ID:    passkey.ID,
			Name:  passkey.Name,
			Added: date.ForHumans(ctx, passkey.CreatedAt),
		}
		if passkey.LastUsedAt != nil {
			listed[i].LastUsed = new(date.ForHumans(ctx, *passkey.LastUsedAt))
		}
	}

	return listed
}

func verify(
	relyingParty *webauthn.WebAuthn, user *models.User, challenge webauthn.SessionData, passkey string,
) (*webauthn.Credential, error) {
	response, err := protocol.ParseCredentialCreationResponseBytes([]byte(passkey))
	if err != nil {
		return nil, err
	}

	return relyingParty.CreateCredential(user, challenge, response)
}

func reject(r *web.Request, err error) *web.Response {
	details := ""
	if rejected, ok := errors.AsType[*protocol.Error](err); ok {
		details = rejected.DevInfo
	}

	slog.WarnContext(r, "A new passkey was rejected.", "error", err, "details", details)

	return web.Invalid("passkey", "We couldn't verify that passkey. Please try again.")
}
