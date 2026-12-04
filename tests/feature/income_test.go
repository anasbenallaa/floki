package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func incomeInput(values map[string]any) map[string]any {
	income := map[string]any{
		"client_id": nil, "client_name": "Sara", "amount": 100000, "received_on": "2026-03-10", "note": "",
	}
	for key, value := range values {
		income[key] = value
	}

	return income
}

func createIncome(client *laraveltest.Client, organization *models.Organization, day string, amount int64) models.Income {
	return client.Create(factories.Income.For("organization", organization), func(i *models.Income) {
		i.ReceivedOn, _ = date.Parse(day)
		i.Amount = amount
	})
}

func TestIncomeNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/income/self-employed/2026").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/income/self-employed/2026").AssertRedirect("/email/verify")
	client.ActingAs(&user).PostJSON("/income", incomeInput(nil)).AssertForbidden()
	client.AssertDatabaseCount("incomes", 0)
}

func TestIncomeHasTheYearsFrom2026ToTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 5, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get("/income").AssertRedirect("/income/self-employed/2027")
	browser.Get("/income/self-employed/2027").
		AssertInertia("income/Show").
		AssertProp("firstYear", 2026).
		AssertProp("lastYear", 2027).
		AssertProp("books.quarter", 2)
	browser.Get("/income/self-employed/2026").AssertProp("books.quarter", 4)
	browser.Get("/income/self-employed/2026?quarter=3").AssertProp("books.quarter", 3)
	browser.Get("/income/self-employed/2026?quarter=5").AssertProp("books.quarter", 4)
	browser.Get("/income/llc/2027").AssertProp("organization", "llc").AssertPropMissing("books")

	for _, path := range []string{"self-employed/2025", "self-employed/2028", "self-employed/now", "bank/2027"} {
		browser.Get("/income/" + path).AssertNotFound()
	}
}

func TestUsersCanAddChangeAndDeleteIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/income", incomeInput(map[string]any{"received_on": "2026-05-20", "note": "Website"})).
		AssertRedirect("/income/self-employed/2026?quarter=2")
	browser.PostJSON("/income", incomeInput(map[string]any{"client_id": acme.ID, "received_on": "2026-04-01", "amount": 123456}))

	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.name", "Acme").
		AssertProp("books.entries.0.client_id", acme.ID).
		AssertProp("books.entries.0.client_name", nil).
		AssertProp("books.entries.0.amount", 123456).
		AssertProp("books.entries.0.tax", 1235).
		AssertProp("books.entries.0.note", nil).
		AssertProp("books.entries.1.name", "Sara").
		AssertProp("books.entries.1.received_on", "2026-05-20").
		AssertProp("books.entries.1.note", "Website").
		AssertProp("books.clients", []any{map[string]any{"id": acme.ID, "name": "Acme"}})

	income := createIncome(client, &organization, "2026-06-01", 100)
	path := fmt.Sprintf("/income/%d", income.ID)
	browser.PatchJSON(path, incomeInput(map[string]any{"received_on": "2026-07-01", "amount": 250})).
		AssertRedirect("/income/self-employed/2026?quarter=3")
	client.AssertDatabaseHas("incomes", db.Values{
		"id": income.ID, "client_name": "Sara", "amount": 250, "received_on": "2026-07-01",
	})

	browser.Delete(path).AssertRedirect("/income/self-employed/2026?quarter=3")
	client.AssertModelMissing(&income)
}

func TestIncomeIsChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Client.For("user", factories.User))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for field, value := range map[string]any{
		"client_id":   theirs.ID,
		"client_name": " ",
		"amount":      0,
		"received_on": "",
	} {
		browser.PostJSON("/income", incomeInput(map[string]any{field: value})).AssertInvalid(field)
	}

	for _, day := range []string{"2025-12-31", "2026-12-03"} {
		browser.PostJSON("/income", incomeInput(map[string]any{"received_on": day})).AssertInvalid("received_on")
	}

	client.AssertDatabaseCount("incomes", 0)

	// Somewhere else, it's already tomorrow...
	browser.PostJSON("/income", incomeInput(map[string]any{"received_on": "2026-12-02"}))
	client.AssertDatabaseCount("incomes", 1)
}

func TestUsersCantSeeOrChangeTheIncomeOfOthers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Income.For("organization",
		factories.Organization.State(factories.SelfEmployed).For("user", factories.User)))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	path := fmt.Sprintf("/income/%d", theirs.ID)

	browser.Get("/income/self-employed/2026").AssertPropMissing("books.entries.0")
	browser.PatchJSON(path, incomeInput(nil)).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&theirs)
}

func TestDeletedClientsLeaveTheirNameOnTheirIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	browser.PostJSON("/income", incomeInput(map[string]any{"client_id": acme.ID}))

	browser.Delete(client.Route("clients.edit", "client", acme.ID))

	client.AssertModelMissing(&acme)
	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.name", "Acme").
		AssertProp("books.entries.0.client_id", nil)
}

func TestEveryQuarterHasWhatItCosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.TravelTo(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))

	createIncome(client, &organization, "2026-01-01", 1_000_000)
	createIncome(client, &organization, "2026-03-31", 2_000_033)
	createIncome(client, &organization, "2026-12-31", 500_000)
	createIncome(client, &organization, "2027-01-01", 900_000)

	client.ActingAs(&user).Get("/income/self-employed/2026").
		AssertProp("books.quarters.0", map[string]any{
			"number": 1, "revenue": 3_000_033, "tax": 30_000, "cnss": 57_000, "fee": 1_000,
			"due": 88_000, "profit": 2_912_033,
			"starts_on": "2026-01-01", "ends_on": "2026-03-31", "due_on": "2026-04-30", "declaration": nil,
		}).
		AssertProp("books.quarters.1", map[string]any{
			"number": 2, "revenue": 0, "tax": 0, "cnss": 0, "fee": 0, "due": 0, "profit": 0,
			"starts_on": "2026-04-01", "ends_on": "2026-06-30", "due_on": "2026-07-31", "declaration": nil,
		}).
		AssertProp("books.quarters.2.due_on", "2026-10-31").
		AssertProp("books.quarters.3.revenue", 500_000).
		AssertProp("books.quarters.3.ends_on", "2026-12-31").
		AssertProp("books.quarters.3.due_on", "2027-01-31")
}

func TestAYearIsComparedWithTheOneBefore(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.TravelTo(time.Date(2027, 5, 10, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	createIncome(client, &organization, "2026-02-01", 1_000_000)
	createIncome(client, &organization, "2026-05-10", 2_000_000)
	createIncome(client, &organization, "2026-05-11", 500_000)
	createIncome(client, &organization, "2026-12-31", 300_000)
	createIncome(client, &organization, "2027-01-01", 900_000)

	browser.Get("/income/self-employed/2027").
		AssertProp("books.before.months", []int64{0, 1_000_000, 0, 0, 2_500_000, 0, 0, 0, 0, 0, 0, 300_000}).
		AssertProp("books.before.quarters.1.revenue", 2_500_000).
		AssertProp("books.before.quarters.3.revenue", 300_000).
		AssertProp("books.before.soFar.0.revenue", 1_000_000).
		AssertProp("books.before.soFar.1.revenue", 2_000_000).
		AssertProp("books.before.soFar.1.tax", 20_000).
		AssertProp("books.before.soFar.3.revenue", 0)
	browser.Get("/income/self-employed/2026").AssertProp("books.before", nil)

	// A year that's over is compared with all of the one before...
	client.TravelTo(time.Date(2028, 2, 1, 12, 0, 0, 0, time.UTC))
	browser.Get("/income/self-employed/2027").AssertProp("books.before.soFar.3.revenue", 300_000)
}

func TestTheContributionGoesByTheTaxOfTheQuarter(t *testing.T) {
	for _, test := range []struct{ revenue, tax, cnss int64 }{
		{1, 0, 300_00},
		{49, 0, 300_00},
		{50, 1, 300_00},
		{12_500_00, 125_00, 300_00},
		{12_501_00, 125_01, 390_00},
		{25_000_00, 250_00, 390_00},
		{25_001_00, 250_01, 570_00},
		{62_500_00, 625_00, 570_00},
		{62_501_00, 625_01, 720_00},
		{125_000_00, 1_250_00, 720_00},
		{125_001_00, 1_250_01, 1_050_00},
		{250_000_00, 2_500_00, 1_050_00},
		{250_001_00, 2_500_01, 1_500_00},
		{625_000_00, 6_250_00, 1_500_00},
		{625_001_00, 6_250_01, 2_250_00},
		{1_250_000_00, 12_500_00, 2_250_00},
		{1_250_001_00, 12_500_01, 3_600_00},
	} {
		quarter := models.NewQuarter(2026, 1, test.revenue)

		if quarter.Tax != test.tax || quarter.CNSS != test.cnss {
			t.Errorf("a revenue of %d has a tax of %d and a contribution of %d, want %d and %d",
				test.revenue, quarter.Tax, quarter.CNSS, test.tax, test.cnss)
		}
	}
}

func TestClientsInMoroccoAboveTheLimitAreNamed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))

	for country, name := range map[string]string{"MA": "Atlas", "FR": "Seine"} {
		saved := client.Create(factories.Client.For("user", &user), func(c *models.Client) {
			c.Name = name
			c.Country = country
		})
		client.CreateMany(3, factories.Income.For("organization", &organization), func(i *models.Income) {
			i.ClientID = &saved.ID
			i.Amount = 40_000_00
		})
	}
	client.CreateMany(2, factories.Income.For("organization", &organization), func(i *models.Income) {
		i.ClientName = new("Sara")
		i.Amount = 40_000_00
	})

	client.ActingAs(&user).Get("/income/self-employed/2026").AssertProp("books.clientsAboveLimit", []string{"Atlas"})
}

func TestQuartersCanBeDeclared(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	createIncome(client, &organization, "2026-06-30", 100_000)
	createIncome(client, &organization, "2026-07-01", 250_000)
	createIncome(client, &organization, "2026-09-30", 250_000)
	createIncome(client, &organization, "2026-10-01", 100_000)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PutJSON("/income/declarations/2026/3", map[string]any{"declared_on": "2026-10-05"}).
		AssertRedirect("/income/self-employed/2026?quarter=3").
		AssertProp("books.quarters.1.declaration", nil).
		AssertProp("books.quarters.2.declaration", map[string]any{"revenue": 500_000, "declared_on": "2026-10-05"})

	// The declared revenue stays, until it's declared again...
	createIncome(client, &organization, "2026-08-01", 100)
	browser.Get("/income/self-employed/2026").AssertProp("books.quarters.2.declaration.revenue", 500_000)
	browser.PutJSON("/income/declarations/2026/3", map[string]any{"declared_on": "2026-11-05"}).
		AssertProp("books.quarters.2.declaration", map[string]any{"revenue": 500_100, "declared_on": "2026-11-05"})
	client.AssertDatabaseCount("declarations", 1)

	other := client.Create(factories.User)
	client.ActingAs(&other).Delete("/income/declarations/2026/3")
	client.AssertDatabaseCount("declarations", 1)

	browser.Delete("/income/declarations/2026/3").AssertRedirect("/income/self-employed/2026?quarter=3")
	client.AssertDatabaseCount("declarations", 0)
}

func TestDeclarationsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for _, day := range []string{"", "2026-09-30", "2026-12-03"} {
		browser.PutJSON("/income/declarations/2026/3", map[string]any{"declared_on": day}).AssertInvalid("declared_on")
	}
	browser.PutJSON("/income/declarations/2026/4", map[string]any{"declared_on": "2026-12-01"}).AssertInvalid("declared_on")

	for _, path := range []string{"2025/1", "2027/1", "2026/0", "2026/5", "2026/last"} {
		browser.PutJSON("/income/declarations/"+path, map[string]any{"declared_on": "2026-12-01"}).AssertNotFound()
	}

	client.AssertDatabaseCount("declarations", 0)
}

func TestSearchFindsIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.Create(factories.Income.For("organization", &organization), func(i *models.Income) {
		i.ClientID = &acme.ID
		i.Note = new("Website")
	})
	client.Create(factories.Income.For("organization",
		factories.Organization.State(factories.SelfEmployed).For("user", factories.User)),
		func(i *models.Income) { i.Note = new("Their website") })
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "website", "Income: Acme, Mar 10, 2026")
	assertFinds(t, browser, "acme revenue", "Income: Acme, Mar 10, 2026")
	browser.GetJSON("/search?q=website").
		AssertJSONPath("6.entries.0.url", "/income/self-employed/2026?quarter=1")
}
