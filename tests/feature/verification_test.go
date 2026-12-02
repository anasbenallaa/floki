package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUnverifiedUsersAreAskedToVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/email/verify")
	client.ActingAs(&user).Get("/email/verify").
		AssertOK().
		AssertInertia("auth/VerifyEmail").
		AssertProp("email", user.Email)
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Error("expected the email to be verified")
	}
}

func TestExpiredVerificationLinksReturnToTheNotice(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	link, err := url.Parse(emails.Queued[auth.VerificationEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(61 * time.Minute)
	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/email/verify")
}
