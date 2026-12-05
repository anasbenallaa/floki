package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanUpdateTheirName(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/Profile")
	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{"name": {"New Name"}, "email": {user.Email}}).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name"})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
	emails.AssertNothingSent()
	client.AssertDatabaseEmpty("alerts")
}

func TestChangingAnEmailRequiresVerifyingItAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{
			"name": {user.Name}, "email": {"New@Example.com"}, "current_password": {"password"},
		}).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{
		"id":                user.ID,
		"email":             "new@example.com",
		"email_verified_at": nil,
	})
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Email changed"})
}

func TestChangingAnEmailTellsTheOldAddress(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{
			"name": {user.Name}, "email": {"new@example.com"}, "current_password": {"password"},
		}).
		AssertRedirect("/settings/profile")

	emails.AssertQueued(func(m mail.Message, email mail.QueuedEmail) bool {
		return m.Subject == "Your email address was changed" &&
			len(email.To) == 1 && email.To[0].Email == user.Email &&
			strings.Contains(m.Text, "new@example.com")
	})
}

func TestChangingAnEmailNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Patch("/settings/profile", url.Values{"name": {user.Name}, "email": {"new@example.com"}}).
		AssertInvalid("current_password")
	browser.Patch("/settings/profile", url.Values{
		"name": {user.Name}, "email": {"new@example.com"}, "current_password": {"wrong"},
	}).AssertInvalid("current_password")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email})
	emails.AssertNothingSent()
	client.AssertDatabaseEmpty("alerts")
}

func TestUsersCantTakeAnotherUsersEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{"name": {user.Name}, "email": {other.Email}}).
		AssertInvalid("email")
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	form := url.Values{
		"current_password":      {"wrong"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}

	client.ActingAs(&user).Get("/settings/password").AssertOK().AssertInertia("settings/Password")
	client.ActingAs(&user).Put("/settings/password", form).AssertInvalid("current_password")

	form.Set("current_password", "password")
	client.ActingAs(&user).Put("/settings/password", form).AssertValid()
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Password changed"})

	client.NewBrowser().
		Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticated()
}
