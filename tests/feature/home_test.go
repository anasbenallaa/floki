package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageOpensTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}
