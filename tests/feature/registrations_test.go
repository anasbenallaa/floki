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

func signUp(changes url.Values) url.Values {
	form := url.Values{
		"name":                  {"Taylor"},
		"email":                 {"Taylor@Example.com"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}
	for field, value := range changes {
		form[field] = value
	}

	return form
}

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/Register")
}

func TestGuestsCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", signUp(nil)).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"name":              "Taylor",
		"email":             "taylor@example.com",
		"email_verified_at": nil,
	})

	emails.AssertQueuedTimes[auth.VerificationEmail](1)
}

func TestRegistrationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/register", signUp(url.Values{"email": {user.Email}})).AssertInvalid("email").AssertGuest()
	client.Post("/register", signUp(url.Values{"password_confirmation": {"different"}})).AssertInvalid("password").AssertGuest()

	client.AssertDatabaseCount("users", 1)
}
