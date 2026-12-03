package feature_test

import (
	"net/url"
	"testing"

	"github.com/go-webauthn/webauthn/protocol"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanLogInWithAPasskey(t *testing.T) {
	client := tests.New(t)
	user, authenticator := createPasskeyUser(t, client)

	for range 2 {
		browser := client.NewBrowser()
		passkey := authenticator.LogIn(startPasskeyLogin(browser))

		browser.Post("/login/passkey", url.Values{"passkey": {passkey}}).
			AssertRedirect("/dashboard").
			AssertAuthenticatedAs(&user)
	}

	client.AssertDatabaseMissing("passkeys", db.Values{"user_id": user.ID, "last_used_at": nil})
}

func TestAPasskeyLoginCanBeRemembered(t *testing.T) {
	client := tests.New(t)
	user, authenticator := createPasskeyUser(t, client)
	browser := client.NewBrowser()

	browser.Post("/login/passkey", url.Values{
		"passkey":  {authenticator.LogIn(startPasskeyLogin(browser))},
		"remember": {"1"},
	}).AssertAuthenticatedAs(&user)

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "remember_token": nil})
}

func TestAPasskeyLoginWorksOnlyOnce(t *testing.T) {
	client := tests.New(t)
	_, authenticator := createPasskeyUser(t, client)
	browser := client.NewBrowser()
	passkey := authenticator.LogIn(startPasskeyLogin(browser))

	browser.Post("/login/passkey", url.Values{"passkey": {passkey}}).AssertAuthenticated()
	browser.Post("/logout", nil).AssertGuest()

	browser.Post("/login/passkey", url.Values{"passkey": {passkey}}).AssertInvalid("passkey").AssertGuest()

	startPasskeyLogin(browser)
	browser.Post("/login/passkey", url.Values{"passkey": {passkey}}).AssertInvalid("passkey").AssertGuest()
}

func TestARemovedPasskeyCantLogIn(t *testing.T) {
	client := tests.New(t)
	_, authenticator := createPasskeyUser(t, client)
	if _, err := db.Table("passkeys").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	browser := client.NewBrowser()

	browser.Post("/login/passkey", url.Values{"passkey": {authenticator.LogIn(startPasskeyLogin(browser))}}).
		AssertInvalid("passkey").
		AssertGuest()
}

func TestInvalidPasskeyLoginsAreRejected(t *testing.T) {
	for name, tamper := range map[string]func(*tests.Authenticator){
		"another site":  func(a *tests.Authenticator) { a.Origin = "https://evil.example" },
		"no user check": func(a *tests.Authenticator) { a.Flags = protocol.FlagUserPresent },
		"a cloned key":  func(a *tests.Authenticator) { a.SignCount = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			_, authenticator := createPasskeyUser(t, client)
			browser := client.NewBrowser()
			tamper(authenticator)

			browser.Post("/login/passkey", url.Values{"passkey": {authenticator.LogIn(startPasskeyLogin(browser))}}).
				AssertInvalid("passkey").
				AssertGuest()
		})
	}
}

func TestAPasskeyCantLogInAsAnotherUser(t *testing.T) {
	client := tests.New(t)
	_, mine := createPasskeyUser(t, client)
	_, theirs := createPasskeyUser(t, client)
	mine.Impersonate(theirs)
	browser := client.NewBrowser()

	browser.Post("/login/passkey", url.Values{"passkey": {mine.LogIn(startPasskeyLogin(browser))}}).
		AssertInvalid("passkey").
		AssertGuest()
}

func createPasskeyUser(t *testing.T, client *laraveltest.Client) (models.User, *tests.Authenticator) {
	t.Helper()

	user := client.Create(factories.User)
	browser := client.NewBrowser().ActingAs(&user)
	authenticator := tests.NewAuthenticator(t, client)
	authenticator.SignCount = 5

	browser.Post("/settings/passkeys", url.Values{"passkey": {authenticator.Register(startPasskey(browser))}}).
		AssertValid()

	return user, authenticator
}

func startPasskeyLogin(browser *laraveltest.Client) protocol.PublicKeyCredentialRequestOptions {
	return browser.PostJSON("/login/passkey/options", nil).
		AssertOK().
		JSON[protocol.PublicKeyCredentialRequestOptions]()
}
