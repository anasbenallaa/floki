package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func frenchClient(registration string, values ...db.Values) db.Values {
	client := db.Values{
		"type": "company", "status": "active", "name": "V2M COURTAGE", "country": "FR", "city": "VILLEFRANCHE-SUR-SAONE",
		"identifiers": map[string]string{"vat_number": "FR47947790051", "registration_number": registration},
	}
	for _, extra := range values {
		for key, value := range extra {
			client[key] = value
		}
	}

	return client
}

func TestACompanyInFranceNeedsItsSIRENOrSIRET(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/clients", frenchClient("")).AssertInvalid("identifiers.registration_number")
	browser.PostJSON("/clients", db.Values{
		"type": "company", "status": "active", "name": "V2M", "country": "FR",
	}).AssertInvalid("identifiers.registration_number")
	// The SIREN has 9 digits and the SIRET 14, and the last digit of the SIREN checks the others...
	for _, wrong := range []string{"94779005", "9477900510", "947790052", "94779005100033 1", "94779005A", "947790052 00033"} {
		browser.PostJSON("/clients", frenchClient(wrong)).AssertInvalid("identifiers.registration_number")
	}
	client.AssertDatabaseCount("clients", 0)

	browser.PostJSON("/clients", frenchClient("947 790 051 00033")).AssertRedirect("/clients")
	browser.PostJSON("/clients", frenchClient("947790051", db.Values{"name": "Second"})).AssertRedirect("/clients")
	client.AssertDatabaseCount("clients", 2)

	saved, err := model.Query[models.Client]().OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.Identifiers.V["registration_number"]; got != "94779005100033" {
		t.Errorf("the SIRET is %q, want the digits only", got)
	}
	if got := saved.Customer().Identifier; got != "SIREN 947790051" {
		t.Errorf("an invoice says %q for the client, want their SIREN", got)
	}
}

func TestOnlyACompanyInFranceNeedsASIREN(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/clients", frenchClient("", db.Values{"type": "individual", "name": "Camille"})).
		AssertRedirect("/clients")
	browser.PostJSON("/clients", db.Values{"type": "company", "status": "active", "name": "Atlas", "country": "MA"}).
		AssertRedirect("/clients")
	browser.PostJSON("/clients", db.Values{"type": "company", "status": "active", "name": "Berlin", "country": "DE"}).
		AssertRedirect("/clients")
	client.AssertDatabaseCount("clients", 3)
}

func TestAClientInFranceThatWasSavedBeforeStillOpensAndSaves(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	v2m := client.Create(factories.Client.For("user", &user), func(c *models.Client) {
		c.Name, c.Country = "V2M COURTAGE", "FR"
		c.Identifiers.V = map[string]string{"vat_number": "FR47947790051", "registration_number": "94779005100033"}
	})
	browser := client.ActingAs(&user)

	browser.Get(fmt.Sprintf("/clients/%d", v2m.ID)).
		AssertProp("client.identifiers.registration_number", "94779005100033").
		AssertProp("client.identifiers.vat_number", "FR47947790051")
	browser.PatchJSON(fmt.Sprintf("/clients/%d", v2m.ID), frenchClient("94779005100033", db.Values{"phone": "0102030405"})).
		AssertRedirect(fmt.Sprintf("/clients/%d", v2m.ID))
	client.AssertDatabaseHas("clients", db.Values{"id": v2m.ID, "phone": "0102030405"})
}

func TestIncomeFromAClientInFranceIsInEurosUntilTheBankPays(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	v2m := client.Create(factories.Client.For("user", &user), func(c *models.Client) {
		c.Name, c.Country = "V2M COURTAGE", "FR"
	})
	client.TravelTo(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	createIncome(client, &organization, "2026-02-10", 1_000_000)

	// An invoice of 1 200 euros is no dirham yet...
	browser.PostJSON("/income", incomeInput(map[string]any{
		"client_id": v2m.ID, "client_name": nil, "issued_on": "2026-11-20", "lines": []any{line("Missions", 1, 120000)},
	})).AssertRedirect("/income/self-employed/2026?quarter=4")

	var pending models.Income
	pending, err := model.Query[models.Income]().WhereEq("client_id", v2m.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pending.Amount != 0 || pending.ForeignAmount == nil || *pending.ForeignAmount != 120000 || *pending.ForeignCurrency != "EUR" || !pending.IsPending() {
		t.Fatalf("the income should wait in euros: %+v", pending)
	}
	client.AssertDatabaseHas("invoices", db.Values{"client_id": v2m.ID, "currency": "EUR"})

	browser.Get("/income/self-employed/2026").
		AssertProp("books.quarters.3.revenue", 0).
		AssertProp("books.quarters.3.tax", 0).
		AssertProp("books.quarters.0.revenue", 1_000_000).
		AssertProp("books.waiting.0.foreign_amount", 120000).
		AssertProp("books.waiting.0.pending", true).
		AssertProp("books.waiting.0.name", "V2M COURTAGE").
		AssertProp("books.waiting.0.invoice.currency", "EUR").
		AssertProp("books.clients.0.country", "FR")
	browser.Get("/").AssertOK()

	// The bank paid 12 750 dirhams on the 2nd of December...
	path := fmt.Sprintf("/income/%d/receipt", pending.ID)
	browser.PutJSON(path, map[string]any{"received_on": "2026-12-02", "amount": 1_275_000}).
		AssertRedirect("/income/self-employed/2026?quarter=4")
	client.AssertDatabaseHas("incomes", db.Values{
		"id": pending.ID, "amount": 1_275_000, "received_on": "2026-12-02", "converted_on": "2026-12-02", "foreign_amount": 120000,
	})

	browser.Get("/income/self-employed/2026").
		AssertProp("books.quarters.3.revenue", 1_275_000).
		AssertProp("books.quarters.3.tax", 12_750).
		AssertProp("books.quarters.0.revenue", 1_000_000).
		AssertProp("books.waiting", []any{}).
		AssertProp("books.entries.1.pending", false).
		AssertProp("books.entries.1.foreign_amount", 120000).
		AssertProp("books.entries.1.rate", 10.625)

	// The bank's amount can be corrected, but not the one that isn't in euros...
	browser.PutJSON(path, map[string]any{"received_on": "2026-12-03", "amount": 1_270_000}).AssertValid()
	client.AssertDatabaseHas("incomes", db.Values{"id": pending.ID, "amount": 1_270_000, "received_on": "2026-12-03"})
	browser.PutJSON(path, map[string]any{"received_on": "2026-12-03", "amount": 0}).AssertInvalid("amount")
	browser.PutJSON(path, map[string]any{"received_on": "2027-01-03", "amount": 1000}).AssertInvalid("received_on")

	mad := createIncome(client, &organization, "2026-03-01", 5000)
	browser.PutJSON(fmt.Sprintf("/income/%d/receipt", mad.ID), map[string]any{"received_on": "2026-12-03", "amount": 1000}).
		AssertInvalid("amount")
	client.AssertDatabaseHas("incomes", db.Values{"id": mad.ID, "amount": 5000, "received_on": "2026-03-01"})
}

func TestDirhamIncomeStaysInDirhams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	acme := client.Create(factories.Client.For("user", &user))
	client.TravelTo(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/income", incomeInput(map[string]any{"client_id": acme.ID, "client_name": nil})).AssertValid()
	income, err := model.Query[models.Income]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if income.Amount != 100000 || income.ForeignAmount != nil || income.ForeignCurrency != nil || income.ConvertedOn != nil || income.IsPending() {
		t.Errorf("income from Morocco should be in dirhams as before: %+v", income)
	}
	client.AssertDatabaseHas("invoices", db.Values{"currency": nil})
}

func TestIncomeInEurosFollowsTheQuarterThatTheBankPaidIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	v2m := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Country = "FR" })
	client.TravelTo(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	// The first quarter is declared, so dirham income can't be added to it, but euros waiting there aren't in it...
	browser.PutJSON("/income/declarations/2026/1", map[string]any{"declared_on": "2026-04-02"}).AssertValid()
	browser.PostJSON("/income", incomeInput(map[string]any{
		"client_id": v2m.ID, "client_name": nil, "issued_on": "2026-03-28", "lines": []any{line("Missions", 1, 50000)},
	})).AssertValid()
	income, err := model.Query[models.Income]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/income/%d/receipt", income.ID)
	browser.PutJSON(path, map[string]any{"received_on": "2026-03-30", "amount": 500000}).
		AssertInvalidMessage("received_on", declaredQuarterError)
	browser.PutJSON(path, map[string]any{"received_on": "2026-04-05", "amount": 500000}).AssertValid()

	browser.Get("/income/self-employed/2026").
		AssertProp("books.quarters.0.revenue", 0).
		AssertProp("books.quarters.1.revenue", 500000)
}

func TestAnInvoiceInEurosKeepsTheDirhamsThatTheBankCredited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	v2m := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name, c.Country = "V2M", "FR" })
	client.TravelTo(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	// A proforma to a client in France is in euros, and so is the income once it's confirmed...
	browser.PostJSON("/invoices", map[string]any{
		"number": "PF2026001", "client_id": v2m.ID, "client_name": nil, "issued_on": "2026-11-01",
		"lines": []any{line("Missions", 2, 30000)},
	})
	client.AssertDatabaseHas("invoices", db.Values{"number": "PF2026001", "currency": "EUR"})
	proforma, err := model.Query[models.Invoice]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser.PostJSON(fmt.Sprintf("/invoices/%d/confirmation", proforma.ID), map[string]any{"paid_on": "2026-11-10"})
	income, err := model.Query[models.Income]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !income.IsPending() || *income.ForeignAmount != 60000 || income.Amount != 0 {
		t.Fatalf("the confirmed invoice should wait for the bank: %+v", income)
	}

	browser.PutJSON(fmt.Sprintf("/income/%d/receipt", income.ID), map[string]any{"received_on": "2026-12-01", "amount": 640000}).AssertValid()

	// Changing the invoice leaves the dirhams and the day of the bank...
	invoicePath := fmt.Sprintf("/invoices/%d", proforma.ID)
	browser.PatchJSON(invoicePath, map[string]any{
		"number": "2026001", "client_id": v2m.ID, "client_name": nil, "issued_on": "2026-11-12",
		"lines": []any{line("Missions", 2, 35000)},
	})
	client.AssertDatabaseHas("incomes", db.Values{
		"id": income.ID, "amount": 640000, "received_on": "2026-12-01", "converted_on": "2026-12-01", "foreign_amount": 70000,
	})
	client.AssertDatabaseHas("invoices", db.Values{"id": proforma.ID, "issued_on": "2026-11-12", "currency": "EUR"})
	browser.Get("/income/self-employed/2026").AssertProp("books.quarters.3.revenue", 640000)
}
