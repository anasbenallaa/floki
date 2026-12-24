package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanSaveAnSMTPAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/email-accounts", url.Values{
			"name":       {"Nexudev mail"},
			"provider":   {"smtp"},
			"host":       {"smtp.example.com"},
			"port":       {"587"},
			"encryption": {"starttls"},
			"username":   {"hello@example.com"},
			"password":   {"top-secret"},
			"api_key":    {"stray-key"},
			"domain":     {"stray.example.com"},
			"notes":      {"Sends the invoices"},
		}).
		AssertRedirect("/vault/email-accounts").
		AssertFlash("toast", "Email account saved")

	account, err := model.Query[models.EmailAccount]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if account.UserID != user.ID || account.Provider != models.SMTP || *account.Host != "smtp.example.com" ||
		*account.Port != 587 || *account.Encryption != models.StartTLS || account.Username.Value != "hello@example.com" ||
		account.Password.Value != "top-secret" || account.Notes.Value != "Sends the invoices" ||
		account.APIKey != nil || account.Domain != nil {
		t.Errorf("the email account wasn't saved as it was entered: %+v", account)
	}
	client.AssertDatabaseMissing("email_accounts", db.Values{"username": "hello@example.com"})
	client.AssertDatabaseMissing("email_accounts", db.Values{"password": "top-secret"})
	client.AssertDatabaseMissing("email_accounts", db.Values{"notes": "Sends the invoices"})

	client.ActingAs(&user).Get("/vault/email-accounts").
		AssertInertia("vault/EmailAccounts").
		AssertProp("emailAccounts", []any{map[string]any{
			"id": account.ID, "name": "Nexudev mail", "provider": "smtp", "host": "smtp.example.com", "domain": nil,
		}}).
		AssertDontSee("hello@example.com").
		AssertDontSee("top-secret")
}

func TestUsersCanSaveTheAPIKeysOfResendAndBrevo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/vault/email-accounts", map[string]any{
		"name": "Transactional", "provider": "resend", "port": nil, "api_key": "re_secret", "domain": "mail.example.com",
	}).AssertRedirect("/vault/email-accounts")
	browser.PostJSON("/vault/email-accounts", map[string]any{
		"name": "Newsletter", "provider": "brevo", "port": nil, "api_key": "xkeysib-secret",
	}).AssertRedirect("/vault/email-accounts")

	accounts, err := model.Query[models.EmailAccount]().OrderBy("name").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	newsletter, transactional := accounts[0], accounts[1]
	if newsletter.Provider != models.Brevo || newsletter.APIKey.Value != "xkeysib-secret" || newsletter.Domain != nil {
		t.Errorf("the Brevo account wasn't saved as it was entered: %+v", newsletter)
	}
	if transactional.Provider != models.Resend || transactional.APIKey.Value != "re_secret" ||
		*transactional.Domain != "mail.example.com" || transactional.Host != nil {
		t.Errorf("the Resend account wasn't saved as it was entered: %+v", transactional)
	}
	client.AssertDatabaseMissing("email_accounts", db.Values{"api_key": "re_secret"})
}

func TestEmailAccountsNeedWhatTheirProviderUses(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Post("/vault/email-accounts", url.Values{"provider": {"smtp"}, "host": {"smtp example"}, "port": {"70000"}}).
		AssertInvalid("name", "host", "port", "encryption").
		AssertValid("api_key", "domain")
	browser.Post("/vault/email-accounts", url.Values{"name": {"Mail"}, "provider": {"resend"}, "domain": {"not a domain"}}).
		AssertInvalid("api_key", "domain").
		AssertValid("host", "port", "encryption")
	browser.Post("/vault/email-accounts", url.Values{"name": {"Mail"}, "provider": {"brevo"}}).
		AssertInvalid("api_key").
		AssertValid("domain")
	browser.Post("/vault/email-accounts", url.Values{"name": {"Mail"}, "provider": {"mailgun"}}).
		AssertInvalid("provider")
	client.AssertDatabaseCount("email_accounts", 0)
}

func TestOpeningAnEmailAccountNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.EmailAccount.For(&user, "user"), func(a *models.EmailAccount) {
		a.Name = "Nexudev mail"
		a.Username = new(crypt.NewEncrypted("hello@example.com"))
		a.Password = new(crypt.NewEncrypted("top-secret"))
		a.Notes = new(crypt.NewEncrypted("Sends the invoices"))
	})
	path := client.Route("email-accounts.show", "account", account.ID)
	browser := client.ActingAs(&user).From(path)

	browser.Get(path).
		AssertInertia("vault/Locked").
		AssertProp("heading", "Nexudev mail").
		AssertDontSee("hello@example.com").
		AssertDontSee("top-secret").
		AssertDontSee("Sends the invoices")

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()
	browser.Get(path).
		AssertInertia("vault/EmailAccount").
		AssertProp("emailAccount.provider", "smtp").
		AssertProp("emailAccount.username", "hello@example.com").
		AssertProp("emailAccount.password", "top-secret").
		AssertProp("emailAccount.api_key", nil).
		AssertProp("emailAccount.notes", "Sends the invoices").
		AssertHeaderContains("Cache-Control", "no-store")

	client.Travel(15 * time.Minute)
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestUsersCanChangeAndDeleteAnEmailAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.EmailAccount.For(&user, "user"))
	path := client.Route("email-accounts.show", "account", account.ID)
	browser := client.ActingAs(&user).From(localPath(path))
	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()

	browser.
		Patch(path, url.Values{
			"name":       {"Newsletter"},
			"provider":   {"brevo"},
			"host":       {"smtp.example.com"},
			"port":       {"587"},
			"encryption": {"starttls"},
			"password":   {"left-behind"},
			"api_key":    {"xkeysib-secret"},
		}).
		AssertRedirect(path).
		AssertFlash("toast", "Email account saved")

	if err := model.Refresh(client.Context(), &account); err != nil {
		t.Fatal(err)
	}
	if account.Name != "Newsletter" || account.Provider != models.Brevo || account.APIKey.Value != "xkeysib-secret" ||
		account.Host != nil || account.Port != nil || account.Encryption != nil || account.Username != nil ||
		account.Password != nil {
		t.Errorf("the email account wasn't changed to Brevo alone: %+v", account)
	}

	browser.Delete(path).AssertRedirect("/vault/email-accounts").AssertFlash("toast", "Email account deleted")
	client.AssertModelMissing(&account)
}

func TestALockedVaultKeepsItsEmailAccountsAsTheyAre(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.EmailAccount.For(&user, "user"), func(a *models.EmailAccount) {
		a.Password = new(crypt.NewEncrypted("top-secret"))
	})
	path := client.Route("email-accounts.show", "account", account.ID)
	browser := client.ActingAs(&user).From(path)

	changed := url.Values{"name": {"Stolen"}, "provider": {"brevo"}, "api_key": {"evil"}}
	browser.Patch(path, changed).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this email account.")
	browser.Delete(path).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this email account.")

	if err := model.Refresh(client.Context(), &account); err != nil {
		t.Fatal(err)
	}
	if account.Password.Value != "top-secret" || account.Name == "Stolen" {
		t.Errorf("the email account changed while the vault was locked: %+v", account)
	}
}

func TestUsersCannotReachTheEmailAccountsOfOthers(t *testing.T) {
	client := tests.New(t)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	account := client.Create(factories.EmailAccount.For(&owner, "user"))
	path := client.Route("email-accounts.show", "account", account.ID)
	browser := client.ActingAs(&stranger)

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertValid()
	browser.Get("/vault/email-accounts").AssertProp("emailAccounts", []any{})
	browser.Get(path).AssertNotFound()
	browser.Patch(path, url.Values{"name": {"Stolen"}, "provider": {"brevo"}, "api_key": {"evil"}}).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&account)
}
