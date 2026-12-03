package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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
		Patch("/settings/profile", url.Values{"name": {user.Name}, "email": {"New@Example.com"}}).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{
		"id":                user.ID,
		"email":             "new@example.com",
		"email_verified_at": nil,
	})
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Email changed"})
}

func TestUsersCantTakeAnotherUsersEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{"name": {user.Name}, "email": {other.Email}}).
		AssertInvalid("email")
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/settings/profile", map[string]string{"password": "wrong"}).AssertInvalid("password")
	client.AssertModelExists(&user)

	client.ActingAs(&user).
		DeleteJSON("/settings/profile", map[string]string{"password": "password"}).
		AssertRedirect("/").
		AssertGuest()
	client.AssertModelMissing(&user)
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
