package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var seedUser = laraveltest.Env(map[string]string{
	"SEED_USER_NAME":     "Taylor",
	"SEED_USER_EMAIL":    "Taylor@Example.com",
	"SEED_USER_PASSWORD": "seeded-password",
})

func TestTheSeededUserCanLogIn(t *testing.T) {
	client := tests.New(t, seedUser)

	client.Seed("users")

	client.AssertDatabaseHas("users", db.Values{"name": "Taylor", "email": "taylor@example.com"})
	client.AssertDatabaseMissing("users", db.Values{"email_verified_at": nil})
	client.Post("/login", url.Values{"email": {"taylor@example.com"}, "password": {"seeded-password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticated()
}

func TestSeedingLeavesAnExistingUserAlone(t *testing.T) {
	client := tests.New(t, seedUser)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Seed("users")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": user.Name})
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
}
