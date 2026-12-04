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
	"SEED_FILE":          "database/seeders/data.example.json",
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

func TestSeedingAddsTheExpensesAndLoansOfTheUser(t *testing.T) {
	client := tests.New(t, seedUser)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Seed("expenses", "loans")

	browser := client.ActingAs(&user)
	browser.Get("/expenses/self-employed/2026").
		AssertProp("latest.lines.0.name", "Rent").
		AssertProp("latest.lines.0.type", "fixed").
		AssertProp("latest.lines.1.amounts", []int{0, 0, 45050, 0, 0, 120000, 0, 0, 0, 0, 0, 0}).
		AssertPropMissing("latest.lines.2")
	browser.Get("/loans?type=borrowed").
		AssertProp("loans.0.name", "Bank").
		AssertProp("loans.0.amount", 500000).
		AssertProp("loans.0.due_on", "2027-01-31").
		AssertProp("loans.0.payments.1.note", "Transfer").
		AssertPropMissing("loans.1")
}

func TestSeedingLeavesExistingExpensesAndLoansAlone(t *testing.T) {
	client := tests.New(t, seedUser)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	client.Create(factories.Loan.For("organization", factories.Organization.State(factories.SelfEmployed).For("user", &user)))
	browser := client.ActingAs(&user)
	browser.PutJSON("/expenses/self-employed/2026", map[string]any{"lines": []any{expenseLine(nil)}})

	client.Seed("expenses", "loans")

	client.AssertDatabaseCount("loans", 1)
	browser.Get("/expenses/self-employed/2026").
		AssertProp("latest.lines.0.name", "Internet").
		AssertPropMissing("latest.lines.1")
}

func TestTheUserIsSeededWithoutAFileOfData(t *testing.T) {
	client := tests.New(t, seedUser, laraveltest.Env(map[string]string{"SEED_FILE": "missing.json"}))

	client.Seed()

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("expense_sheets", 0)
	client.AssertDatabaseCount("loans", 0)
}
