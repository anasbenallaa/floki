package feature_test

import (
	"net/url"
	"testing"
	"time"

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

func TestSeedingAddsTheClientsAndTheirIncome(t *testing.T) {
	client := tests.New(t, seedUser)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))

	client.Seed("invoices")

	browser := client.ActingAs(&user)
	browser.Get("/clients").
		AssertProp("clients.0.name", "Northwind Studio").
		AssertProp("clients.0.identifiers.trade_register", "12345").
		AssertProp("clients.0.city", "Rabat").
		AssertProp("clients.1.name", "Sara").
		AssertPropMissing("clients.2")
	browser.Get("/invoices").
		AssertProp("invoices.2.number", "2026001").
		AssertProp("invoices.2.proforma", false).
		AssertProp("invoices.2.customer.identifier", "ICE 001234567000089").
		AssertProp("invoices.2.total", 1200000).
		AssertProp("invoices.2.issued_on", "2026-01-05").
		AssertProp("invoices.2.lines.1.description", "Hosting, per month").
		AssertProp("invoices.1.number", "2026002").
		AssertProp("invoices.1.customer.identifier", "CIN AB123456").
		AssertProp("invoices.0.number", "2026003").
		AssertProp("invoices.0.customer.name", "Someone else").
		AssertProp("invoices.0.client_id", nil).
		AssertProp("invoices.0.total", 120000).
		AssertPropMissing("invoices.3")
	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.amount", 1200000).
		AssertProp("books.entries.0.note", "Website, Hosting, per month").
		AssertProp("books.entries.2.amount", 120000)
}

func TestSeedingCorrectsTheInvoicesWithTheSameNumbers(t *testing.T) {
	client := tests.New(t, seedUser)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	sara := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Sara" })
	wrong := createInvoice(client, &organization, "2026002")
	createInvoice(client, &organization, "2026007")

	client.Seed("clients", "invoices")
	client.Seed("invoices")

	client.AssertDatabaseCount("clients", 2)
	client.AssertDatabaseHas("clients", db.Values{"id": sara.ID, "type": sara.Type})
	client.AssertDatabaseCount("incomes", 4)
	client.AssertDatabaseCount("invoices", 4)
	client.AssertDatabaseHas("invoices", db.Values{"id": wrong.ID, "client_id": sara.ID, "issued_on": "2026-02-10"})
	client.AssertDatabaseHas("incomes", db.Values{
		"id": *wrong.IncomeID, "client_id": sara.ID, "amount": 50000, "received_on": "2026-02-10", "note": "Logo",
	})
}

func TestTheUserIsSeededWithoutAFileOfData(t *testing.T) {
	client := tests.New(t, seedUser, laraveltest.Env(map[string]string{"SEED_FILE": "missing.json"}))

	client.Seed("users", "expenses", "loans", "clients", "invoices")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("expense_sheets", 0)
	client.AssertDatabaseCount("loans", 0)
	client.AssertDatabaseCount("clients", 0)
	client.AssertDatabaseCount("incomes", 0)
	client.AssertDatabaseCount("invoices", 0)
}
