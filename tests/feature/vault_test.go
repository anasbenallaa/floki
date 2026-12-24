package feature_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheVaultNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/vault").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/vault").AssertRedirect("/email/verify")
}

func TestUsersCanSaveALoginForSeveralWebsites(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/logins", url.Values{
			"websites[]": {
				"Shop.Example.com",
				"https://me:secret@admin.example.com/login/?token=secret#top",
				"http://localhost:8001",
				"https://shop.example.com/",
			},
			"username": {"me@example.com"},
			"password": {" pass word "},
			"notes":    {"Ask Sara for access"},
		}).
		AssertRedirect("/vault").
		AssertFlash("toast", "Login saved")

	login, err := model.Query[models.Login]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if login.UserID != user.ID || login.Password.Value != " pass word " || login.Notes.Value != "Ask Sara for access" {
		t.Errorf("the login wasn't saved as it was entered: %+v", login)
	}
	client.AssertDatabaseMissing("logins", db.Values{"password": " pass word "})
	client.AssertDatabaseMissing("logins", db.Values{"notes": "Ask Sara for access"})

	client.ActingAs(&user).Get("/vault").
		AssertInertia("vault/Index").
		AssertProp("logins", []any{map[string]any{
			"id":       login.ID,
			"websites": []string{"shop.example.com", "admin.example.com/login", "http://localhost:8001"},
			"username": "me@example.com",
		}})
}

func TestLoginsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/logins", url.Values{
			"websites[]": {"example.com", "", "my bank", "bank", "javascript://example.com/%0aalert(1)"},
			"password":   {""},
			"notes":      {"Ask Sara for access"},
		}).
		AssertInvalid("websites.1", "websites.2", "websites.3", "websites.4", "password").
		AssertSessionMissingInput("notes")
	client.ActingAs(&user).Post("/vault/logins", url.Values{"password": {"secret"}}).AssertInvalid("websites")
	client.AssertDatabaseCount("logins", 0)
}

func TestOpeningALoginNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	login := client.Create(factories.Login.For(&user, "user"), func(l *models.Login) {
		l.Password = crypt.NewEncrypted("hunter2")
		l.Notes = new(crypt.NewEncrypted("Ask Sara for access"))
	})
	path := client.Route("logins.show", "login", login.ID)
	browser := client.ActingAs(&user).From(path)

	browser.Get(path).AssertInertia("vault/Locked").AssertDontSee("hunter2").AssertDontSee("Ask Sara")
	browser.Post("/vault/unlock", url.Values{"password": {"wrong"}}).AssertInvalid("password")
	browser.Get(path).AssertInertia("vault/Locked")

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()
	browser.Get(path).
		AssertInertia("vault/Login").
		AssertProp("login.password", "hunter2").
		AssertProp("login.notes", "Ask Sara for access").
		AssertHeaderContains("Cache-Control", "no-store")

	client.Travel(15 * time.Minute)
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestAPasskeyOpensALogin(t *testing.T) {
	client := tests.New(t)
	user, authenticator := createPasskeyUser(t, client)
	login := client.Create(factories.Login.For(&user, "user"))
	path := client.Route("logins.show", "login", login.ID)
	browser := client.NewBrowser().ActingAs(&user).From(path)

	browser.Get(path).AssertInertia("vault/Locked").AssertProp("hasPasskey", true)

	passkey := authenticator.LogIn(startPasskeyUnlock(browser))
	browser.Post("/vault/unlock/passkey", url.Values{"passkey": {passkey}}).AssertRedirectBackWithoutErrors()
	browser.Get(path).AssertInertia("vault/Login")

	client.Travel(15 * time.Minute)
	browser.Get(path).AssertInertia("vault/Locked")
	browser.Post("/vault/unlock/passkey", url.Values{"passkey": {passkey}}).AssertInvalid("passkey")
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestThePasskeyOfAnotherUserDoesntOpenALogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, theirs := createPasskeyUser(t, client)
	login := client.Create(factories.Login.For(&user, "user"))
	path := client.Route("logins.show", "login", login.ID)
	browser := client.NewBrowser().ActingAs(&user).From(path)

	browser.Get(path).AssertProp("hasPasskey", false)
	browser.Post("/vault/unlock/passkey", url.Values{"passkey": {theirs.LogIn(startPasskeyUnlock(browser))}}).
		AssertInvalid("passkey")
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestUsersCanChangeAndDeleteALogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	login := client.Create(factories.Login.For(&user, "user"), func(l *models.Login) {
		l.Notes = new(crypt.NewEncrypted("Ask Sara for access"))
	})
	path := client.Route("logins.show", "login", login.ID)
	browser := client.ActingAs(&user).From(localPath(path))
	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()

	browser.
		Patch(path, url.Values{
			"websites[]": {"example.com", "example.org"},
			"username":   {""},
			"password":   {"new-secret"},
			"notes":      {""},
		}).
		AssertRedirect(path).
		AssertFlash("toast", "Login saved")

	if err := model.Refresh(client.Context(), &login); err != nil {
		t.Fatal(err)
	}
	if len(login.Websites.V) != 2 || login.Username != nil || login.Password.Value != "new-secret" || login.Notes != nil {
		t.Errorf("the login wasn't changed: %+v", login)
	}

	browser.Delete(path).AssertRedirect("/vault").AssertFlash("toast", "Login deleted")
	client.AssertModelMissing(&login)
}

func TestALockedVaultKeepsItsLoginsAsTheyAre(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	login := client.Create(factories.Login.For(&user, "user"), func(l *models.Login) {
		l.Password = crypt.NewEncrypted("hunter2")
	})
	path := client.Route("logins.show", "login", login.ID)
	browser := client.ActingAs(&user).From(path)

	changed := url.Values{"websites[]": {"evil.example.com"}, "password": {"stolen"}}
	browser.Patch(path, changed).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this login.")
	browser.Delete(path).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this login.")

	if err := model.Refresh(client.Context(), &login); err != nil {
		t.Fatal(err)
	}
	if login.Password.Value != "hunter2" || slices.Contains(login.Websites.V, "evil.example.com") {
		t.Errorf("the login changed while the vault was locked: %+v", login)
	}

	// Once the vault is unlocked, it can change, and it locks again when the time is up...
	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()
	client.Travel(15 * time.Minute)
	browser.Delete(path).AssertRedirect(path)
	client.AssertModelExists(&login)
}

func TestUsersCannotReachTheLoginsOfOthers(t *testing.T) {
	client := tests.New(t)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	login := client.Create(factories.Login.For(&owner, "user"))
	path := client.Route("logins.show", "login", login.ID)
	browser := client.ActingAs(&stranger)

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertValid()
	browser.Get("/vault").AssertProp("logins", []any{})
	browser.Get(path).AssertNotFound()
	browser.Patch(path, url.Values{"websites[]": {"example.com"}, "password": {"stolen"}}).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&login)
}

func startPasskeyUnlock(browser *laraveltest.Client) protocol.PublicKeyCredentialRequestOptions {
	return browser.PostJSON("/vault/unlock/passkey/options", nil).
		AssertOK().
		JSON[protocol.PublicKeyCredentialRequestOptions]()
}

// localPath is how a page sends its own address as the referrer: web.Back only follows the same origin.
func localPath(address string) string {
	return strings.TrimPrefix(address, "http://localhost")
}
