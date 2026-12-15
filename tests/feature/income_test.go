package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// line is a service on an invoice, with its price in cents.
func line(description string, quantity float64, price int64) map[string]any {
	return map[string]any{"description": description, "quantity": quantity, "price": price}
}

func incomeInput(values map[string]any) map[string]any {
	income := map[string]any{
		"client_id": nil, "client_name": "Sara", "issued_on": "2026-03-10", "lines": []any{line("Website", 1, 100000)},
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
	browser.Get("/income/llc").AssertRedirect("/income/llc/2027")
	browser.Get("/income/self-employed").AssertRedirect("/income/self-employed/2027")
	browser.Get("/income/bank").AssertNotFound()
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

	browser.PostJSON("/income", incomeInput(map[string]any{"issued_on": "2026-05-20"})).
		AssertRedirect("/income/self-employed/2026?quarter=2")
	browser.PostJSON("/income", incomeInput(map[string]any{
		"client_id": acme.ID,
		"issued_on": "2026-04-01",
		// The half a cent of 1.5 × 156.37 is rounded...
		"lines": []any{line("Design", 2, 50000), line("Hosting, per month", 1.5, 15637)},
	}))

	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.name", "Acme").
		AssertProp("books.entries.0.client_id", acme.ID).
		AssertProp("books.entries.0.client_name", nil).
		AssertProp("books.entries.0.amount", 123456).
		AssertProp("books.entries.0.tax", 1235).
		AssertProp("books.entries.0.note", "Design, Hosting, per month").
		AssertProp("books.entries.0.invoice.lines.1", line("Hosting, per month", 1.5, 15637)).
		AssertProp("books.entries.1.name", "Sara").
		AssertProp("books.entries.1.received_on", "2026-05-20").
		AssertProp("books.entries.1.note", "Website").
		AssertProp("books.clients", []any{map[string]any{"id": acme.ID, "name": "Acme", "country": "MA"}})

	invoice := createInvoice(client, &organization, "2026009")
	path := fmt.Sprintf("/income/%d", *invoice.IncomeID)
	browser.PatchJSON(path, incomeInput(map[string]any{"issued_on": "2026-07-01", "lines": []any{line("Logo", 1, 250)}})).
		AssertRedirect("/income/self-employed/2026?quarter=3")
	client.AssertDatabaseHas("incomes", db.Values{
		"id": *invoice.IncomeID, "client_name": "Sara", "amount": 250, "received_on": "2026-07-01", "note": "Logo",
	})
	client.AssertDatabaseHas("invoices", db.Values{
		"id": invoice.ID, "client_name": "Sara", "issued_on": "2026-07-01", "number": "2026009",
	})

	browser.Delete(path).AssertRedirect("/income/self-employed/2026?quarter=3")
	client.AssertModelMissing(&invoice)
	client.AssertDatabaseCount("incomes", 2)
}

func TestIncomeWithoutAnInvoiceCanBeSeenAndChanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	income := createIncome(client, &organization, "2026-11-02", 120000)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	path := fmt.Sprintf("/income/%d", income.ID)

	browser.Get("/income/self-employed/2026?quarter=4").
		AssertOK().
		AssertProp("books.entries.0.id", income.ID).
		AssertProp("books.entries.0.amount", 120000).
		AssertProp("books.entries.0.invoice", nil).
		AssertProp("books.quarters.3.revenue", 120000)

	browser.PatchJSON(path, map[string]any{
		"client_id": acme.ID, "received_on": "2026-11-10", "amount": 150000, "note": "Without an invoice",
	}).AssertRedirect("/income/self-employed/2026?quarter=4")
	client.AssertDatabaseHas("incomes", db.Values{
		"id": income.ID, "client_id": acme.ID, "client_name": nil, "amount": 150000, "received_on": "2026-11-10",
		"note": "Without an invoice",
	})
	client.AssertDatabaseCount("invoices", 0)

	browser.Delete(path).AssertRedirect("/income/self-employed/2026?quarter=4")
	client.AssertDatabaseCount("incomes", 0)
}

func TestIncomeIsChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Client.For("user", factories.User))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for _, test := range []struct {
		values  map[string]any
		invalid string
	}{
		{map[string]any{"client_id": theirs.ID}, "client_id"},
		{map[string]any{"client_name": " "}, "client_name"},
		{map[string]any{"issued_on": ""}, "issued_on"},
		{map[string]any{"issued_on": "2025-12-31"}, "issued_on"},
		{map[string]any{"issued_on": "2026-12-03"}, "issued_on"},
		{map[string]any{"lines": []any{}}, "lines"},
		{map[string]any{"lines": []any{line(" ", 1, 100)}}, "lines.0.description"},
		{map[string]any{"lines": []any{line("Website", 1, 100), line("Hosting", 0, 100)}}, "lines.1.quantity"},
		{map[string]any{"lines": []any{line("Website", 1.255, 100)}}, "lines.0.quantity"},
		{map[string]any{"lines": []any{line("Website", 1, 0)}}, "lines.0.price"},
		{map[string]any{"lines": []any{line("Website", 0.01, 49)}}, "lines"},
	} {
		browser.PostJSON("/income", incomeInput(test.values)).AssertInvalid(test.invalid)
	}

	client.AssertDatabaseCount("incomes", 0).AssertDatabaseCount("invoices", 0)

	// Somewhere else, it's already tomorrow...
	browser.PostJSON("/income", incomeInput(map[string]any{"issued_on": "2026-12-02"}))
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
		AssertProp("books.quarters.2.declaration.revenue", 500_000).
		AssertProp("books.quarters.2.declaration.declared_on", "2026-10-05")

	// The declared revenue stays, until it's declared again...
	createIncome(client, &organization, "2026-08-01", 100)
	browser.Get("/income/self-employed/2026").AssertProp("books.quarters.2.declaration.revenue", 500_000)
	browser.PutJSON("/income/declarations/2026/3", map[string]any{"declared_on": "2026-11-05"}).
		AssertProp("books.quarters.2.declaration.revenue", 500_100).
		AssertProp("books.quarters.2.declaration.declared_on", "2026-11-05")
	client.AssertDatabaseCount("declarations", 1)

	other := client.Create(factories.User)
	client.ActingAs(&other).Delete("/income/declarations/2026/3")
	client.AssertDatabaseCount("declarations", 1)

	browser.Delete("/income/declarations/2026/3").AssertRedirect("/income/self-employed/2026?quarter=3")
	client.AssertDatabaseCount("declarations", 0)
}

func TestDeclarationsKeepTheirPapers(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	declare := url.Values{"_method": {"PUT"}, "declared_on": {"2026-10-05"}}
	proof := webtest.File{Field: "proof", Name: "declaration.pdf", Content: []byte("%PDF-1.7\n%%EOF")}
	notice := webtest.File{Field: "payment_notice", Name: "avis.pdf", Content: []byte("%PDF-1.7\n%%EOF")}

	browser.Upload("/income/declarations/2026/3", declare, proof).AssertValid()
	browser.Get("/income/declarations/2026/3/payment-notice").AssertNotFound()
	browser.Upload("/income/declarations/2026/3", declare, notice).AssertValid()

	first, err := model.Query[models.Declaration]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser.Get("/income/declarations/2026/3/proof").AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", `inline; filename="Q3 2026 declaration.pdf"`)
	browser.Get("/income/declarations/2026/3/payment-notice").AssertOK().
		AssertHeader("Content-Disposition", `inline; filename="Q3 2026 payment notice.pdf"`)
	browser.Get("/income/declarations/2026/3/receipt").AssertNotFound()
	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/income/declarations/2026/3/proof").AssertNotFound()

	// A new date keeps the papers, and a new paper replaces the old one...
	browser.PutJSON("/income/declarations/2026/3", map[string]any{"declared_on": "2026-10-06", "proof": nil}).AssertValid()
	browser.Upload("/income/declarations/2026/3", declare, proof).AssertValid()

	second, err := model.Query[models.Declaration]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if *second.ProofPath == *first.ProofPath || *second.PaymentNoticePath != *first.PaymentNoticePath {
		t.Fatalf("the proof should be new and the notice the same, got %v", second)
	}
	client.Disk("local").AssertMissing(*first.ProofPath).AssertExists(*second.ProofPath)

	browser.Delete("/income/declarations/2026/3").AssertRedirect("/income/self-employed/2026?quarter=3")
	client.Disk("local").AssertMissing(*second.ProofPath).AssertMissing(*second.PaymentNoticePath)
}

func TestDeclarationsAreChecked(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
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

	page := []byte("<html><script></script></html>")
	browser.Upload("/income/declarations/2026/3", url.Values{"_method": {"PUT"}, "declared_on": {"2026-10-05"}},
		webtest.File{Field: "proof", Name: "declaration.pdf", Content: page},
		webtest.File{Field: "payment_notice", Name: "avis.pdf", Content: page},
	).AssertInvalid("proof", "payment_notice")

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

const declaredQuarterError = "This quarter is declared. Remove the declaration to add or change income."

func TestDeclaredQuartersLockTheirIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	q1 := createIncome(client, &organization, "2026-03-10", 120000)
	q4 := createIncome(client, &organization, "2026-11-02", 50000)
	path := fmt.Sprintf("/income/%d", q1.ID)
	openPath := fmt.Sprintf("/income/%d", q4.ID)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PutJSON("/income/declarations/2026/1", map[string]any{"declared_on": "2026-04-02"}).
		AssertRedirect("/income/self-employed/2026?quarter=1")
	browser.Get("/income/self-employed/2026?quarter=1").
		AssertOK().
		AssertProp("books.quarters.0.declaration.declared_on", "2026-04-02").
		AssertProp("books.quarters.0.declaration.revenue", 120000)
	browser.Get("/income/self-employed/2026?quarter=4").
		AssertProp("books.quarters.3.declaration", nil)

	browser.PostJSON("/income", incomeInput(map[string]any{"issued_on": "2026-03-15"})).
		AssertInvalidMessage("issued_on", declaredQuarterError)
	browser.PatchJSON(path, map[string]any{
		"client_name": "Sara", "received_on": "2026-03-10", "amount": 150000, "note": "Changed",
	}).AssertInvalidMessage("received_on", declaredQuarterError)
	browser.PatchJSON(path, map[string]any{
		"client_name": "Sara", "received_on": "2026-11-10", "amount": 120000, "note": "",
	}).AssertInvalidMessage("received_on", declaredQuarterError)
	browser.PatchJSON(openPath, map[string]any{
		"client_name": "Sara", "received_on": "2026-03-20", "amount": 50000, "note": "",
	}).AssertInvalidMessage("received_on", declaredQuarterError)
	browser.Delete(path).AssertInvalidMessage("received_on", declaredQuarterError)

	client.AssertDatabaseHas("incomes", db.Values{"id": q1.ID, "amount": 120000, "received_on": "2026-03-10"})
	client.AssertDatabaseHas("incomes", db.Values{"id": q4.ID, "amount": 50000, "received_on": "2026-11-02"})
	client.AssertDatabaseCount("incomes", 2)

	// Income of an open quarter can still change...
	browser.PostJSON("/income", incomeInput(map[string]any{"issued_on": "2026-11-15"})).AssertValid()
	browser.PatchJSON(openPath, map[string]any{
		"client_name": "Sara", "received_on": "2026-11-12", "amount": 55000, "note": "Open",
	}).AssertRedirect("/income/self-employed/2026?quarter=4")

	browser.Delete("/income/declarations/2026/1").AssertRedirect("/income/self-employed/2026?quarter=1")
	browser.Get("/income/self-employed/2026?quarter=1").AssertProp("books.quarters.0.declaration", nil)

	browser.PostJSON("/income", incomeInput(map[string]any{"issued_on": "2026-03-15"})).AssertValid()
	browser.PatchJSON(path, map[string]any{
		"client_name": "Sara", "received_on": "2026-03-20", "amount": 130000, "note": "Unlocked",
	}).AssertRedirect("/income/self-employed/2026?quarter=1")
	browser.PatchJSON(openPath, map[string]any{
		"client_name": "Sara", "received_on": "2026-03-18", "amount": 55000, "note": "Moved in",
	}).AssertRedirect("/income/self-employed/2026?quarter=1")
	browser.Delete(path).AssertRedirect("/income/self-employed/2026?quarter=1")
	client.AssertDatabaseMissing("incomes", db.Values{"id": q1.ID})
}
