package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Get("/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")
	client.Post("/forgot-password", url.Values{"email": {strings.ToUpper(user.Email)}}).AssertRedirect("/forgot-password")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	page := client.Get(link.RequestURI()).AssertOK().AssertInertia("auth/ResetPassword").AssertProp("email", user.Email)

	client.Post("/reset-password", url.Values{
		"token":                 {page.Prop[string]("token")},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "Password reset"})

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertAuthenticated()
}

func TestUnknownEmailsGetTheSameResponseButNoResetLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Get("/forgot-password")
	client.Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertRedirect("/forgot-password").
		AssertFlash("status", "If that email has an account, we've sent it a reset link.")
	emails.AssertNothingSent()
}

func TestPasswordsCantBeResetWithAnInvalidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/reset-password", url.Values{
		"token":                 {"invalid"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("email")
}
