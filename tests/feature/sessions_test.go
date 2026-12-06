package feature_test

import (
	"net/url"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Post("/login", url.Values{"email": {"Taylor@Example.com"}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticated()
}

func TestRedirectsKeepHTTPSOnlyBehindAProxyOfOurs(t *testing.T) {
	client := tests.New(t)

	for ip, want := range map[string]string{
		"10.0.1.5":    "https://example.com/login",
		"203.0.113.7": "http://example.com/login",
	} {
		client.WithIP(ip).WithHeader("X-Forwarded-Proto", "https").WithoutRedirects().
			Get("/dashboard").
			AssertHeader("Location", want)
	}
}

func TestUsersCantLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginsAreThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	login := url.Values{"email": {user.Email}, "password": {"password"}}
	client.Post("/login", login).AssertInvalid("email").AssertGuest()

	client.Travel(2 * time.Minute)
	client.Post("/login", login).AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}
