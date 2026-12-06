package feature_test

import (
	"encoding/base64"
	"net/url"
	"testing"

	"github.com/go-webauthn/webauthn/protocol"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPasskeysNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/settings/passkeys").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/settings/passkeys").AssertRedirect("/email/verify")
	client.ActingAs(&user).
		PostJSON("/settings/passkeys/options", map[string]string{"name": "Laptop", "password": "password"}).
		AssertForbidden()
}

func TestUsersSeeOnlyTheirOwnPasskeys(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Passkey.For("user", &user), func(p *models.Passkey) { p.Name = "Laptop" })
	client.Create(factories.Passkey.For("user", factories.User))

	client.ActingAs(&user).Get("/settings/passkeys").
		AssertOK().
		AssertInertia("settings/Passkeys").
		AssertProp("passkeys.0.name", "Laptop").
		AssertProp("passkeys.0.last_used", nil).
		AssertPropMissing("passkeys.1")
}

func TestUsersCanAddAPasskey(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	passkey := tests.NewAuthenticator(t, client).Register(startPasskey(browser))

	browser.Post("/settings/passkeys", url.Values{"passkey": {passkey}}).
		AssertRedirect("/settings/passkeys").
		AssertFlash("toast", "Passkey added")

	client.AssertDatabaseHas("passkeys", db.Values{"user_id": user.ID, "name": "Laptop", "last_used_at": nil})
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Passkey added"})
}

func TestAddingAPasskeyNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PostJSON("/settings/passkeys/options", map[string]string{"name": "Laptop", "password": "wrong"}).
		AssertInvalid("password").
		AssertSessionMissing("passkey_registration")
}

func TestAPasskeyCantBeAddedTwice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	authenticator := tests.NewAuthenticator(t, client)

	options := startPasskey(browser)
	passkey := authenticator.Register(options)
	browser.Post("/settings/passkeys", url.Values{"passkey": {passkey}}).AssertValid()
	browser.Post("/settings/passkeys", url.Values{"passkey": {passkey}}).AssertInvalid("passkey")

	options = startPasskey(browser)
	if len(options.CredentialExcludeList) != 1 {
		t.Errorf("the options exclude %d passkeys, want 1", len(options.CredentialExcludeList))
	}
	browser.Post("/settings/passkeys", url.Values{"passkey": {authenticator.Register(options)}}).
		AssertInvalidMessage("passkey", "already been added")

	client.AssertDatabaseCount("passkeys", 1)
}

func TestAPasskeyMustComeFromThisSiteAndVerifyTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	phished := tests.NewAuthenticator(t, client)
	phished.Origin = "https://evil.example"
	browser.Post("/settings/passkeys", url.Values{"passkey": {phished.Register(startPasskey(browser))}}).
		AssertInvalid("passkey")

	unverified := tests.NewAuthenticator(t, client)
	unverified.Flags = protocol.FlagUserPresent
	browser.Post("/settings/passkeys", url.Values{"passkey": {unverified.Register(startPasskey(browser))}}).
		AssertInvalid("passkey")

	browser.Post("/settings/passkeys", url.Values{"passkey": {"not a passkey"}}).AssertInvalid("passkey")

	client.AssertDatabaseEmpty("passkeys")
}

func TestUsersCanAddAPasskeyAfterRemovingOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	authenticator := tests.NewAuthenticator(t, client)

	browser.Post("/settings/passkeys", url.Values{"passkey": {authenticator.Register(startPasskey(browser))}}).
		AssertValid()

	passkey, err := model.Query[models.Passkey]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser.DeleteJSON(client.Route("passkeys.destroy", "passkey", &passkey), map[string]string{"password": "password"}).
		AssertRedirect("/settings/passkeys")
	client.AssertModelMissing(&passkey)

	options := startPasskey(browser)
	if len(options.CredentialExcludeList) != 0 {
		t.Errorf("the options exclude %d passkeys after removal, want 0", len(options.CredentialExcludeList))
	}

	browser.Post("/settings/passkeys", url.Values{"passkey": {authenticator.Register(options)}}).
		AssertRedirect("/settings/passkeys").
		AssertFlash("toast", "Passkey added")

	client.AssertDatabaseCount("passkeys", 1)
}

func TestUsersCanRemoveOnlyTheirOwnPasskeys(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := client.Create(factories.Passkey.For("user", &user))
	theirs := client.Create(factories.Passkey.For("user", factories.User))

	password := map[string]string{"password": "password"}

	client.ActingAs(&user).DeleteJSON(client.Route("passkeys.destroy", "passkey", &theirs), password).AssertNotFound()
	client.AssertModelExists(&theirs)

	client.ActingAs(&user).DeleteJSON(client.Route("passkeys.destroy", "passkey", &mine), password).
		AssertRedirect("/settings/passkeys")
	client.AssertModelMissing(&mine)
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Passkey removed"})
}

func TestRemovingAPasskeyNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	passkey := client.Create(factories.Passkey.For("user", &user))

	client.ActingAs(&user).
		DeleteJSON(client.Route("passkeys.destroy", "passkey", &passkey), map[string]string{"password": "wrong"}).
		AssertInvalid("password")

	client.AssertModelExists(&passkey)
}

func TestPasskeysIdentifyTheUserWithText(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	options := startPasskey(client.ActingAs(&user))

	id, err := base64.RawURLEncoding.DecodeString(options.User.ID.(string))
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "passkey_user_id": string(id)})
}

func startPasskey(browser *laraveltest.Client) protocol.PublicKeyCredentialCreationOptions {
	return browser.
		PostJSON("/settings/passkeys/options", map[string]string{"name": "Laptop", "password": "password"}).
		AssertOK().
		JSON[protocol.PublicKeyCredentialCreationOptions]()
}
