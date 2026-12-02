package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLogInFromProtectedPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/dashboard", "/settings/profile", "/settings/password", "/settings/appearance"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestTheDashboardSharesTheUserWithoutSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
}

func TestTheSidebarRemembersWhetherItIsOpen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertProp("sidebarOpen", true)
	client.ActingAs(&user).WithCookie("sidebar_state", "false").Get("/dashboard").AssertProp("sidebarOpen", false)
}
