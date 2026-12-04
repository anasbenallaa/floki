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

func invoiceInput(values map[string]any) map[string]any {
	input := incomeInput(map[string]any{"number": "2026001", "invoice_design_id": ""})
	for key, value := range values {
		input[key] = value
	}

	return input
}

func createInvoice(client *laraveltest.Client, organization *models.Organization, number string) models.Invoice {
	income := createIncome(client, organization, "2026-03-10", 100000)

	return client.Create(factories.Invoice.For("organization", organization).For("income", &income),
		func(i *models.Invoice) { i.Number = number })
}

func TestInvoicesNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/invoices").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/invoices").AssertRedirect("/email/verify")
}

func TestIncomeGetsAnInvoiceWithTheNextNumberOfItsYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for _, day := range []string{"2026-05-20", "2026-02-01", "2027-01-05", "2026-11-30"} {
		browser.PostJSON("/income", incomeInput(map[string]any{"received_on": day}))
	}

	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.invoice.number", "2026002").
		AssertProp("books.entries.1.invoice.number", "2026001").
		AssertProp("books.entries.2.invoice.number", "2026003")
	browser.Get("/income/self-employed/2027").AssertProp("books.entries.0.invoice.number", "2027001")
	browser.Get("/invoices").
		AssertInertia("invoices/Index").
		AssertProp("invoices.0.number", "2026003").
		AssertProp("invoices.0.customer.name", "Sara").
		AssertProp("invoices.0.amount", 100000).
		AssertProp("invoices.0.received_on", "2026-11-30").
		AssertPropMissing("invoices.4").
		AssertProp("organization.type", "self-employed")
	browser.Get("/invoices/create").AssertProp("numbers", map[string]any{"2026": "2026004", "2027": "2027002"})
}

func TestInvoicesCountOnFromTheLastOneOfTheYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for _, test := range []struct{ number, next string }{
		{"2026007", "2026008"},
		{"INV-2026-099", "INV-2026-100"},
		// Numbers that are taken are left out...
		{"2026006", "2026009"},
		{"Deposit", "2026010"},
	} {
		browser.PostJSON("/invoices", invoiceInput(map[string]any{"number": test.number}))
		browser.PostJSON("/income", incomeInput(nil)).AssertFlash("toast", "Income added with invoice "+test.next)
	}

	client.AssertDatabaseCount("invoices", 8)
	client.AssertDatabaseHas("invoices", db.Values{"organization_id": organization.ID, "number": "INV-2026-100"})
}

func TestInvoicesCanBeAddedWithTheirIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/invoices", invoiceInput(map[string]any{"note": "Website", "number": "2026010"})).
		AssertFlash("toast", "Invoice created").
		AssertInertia("invoices/Edit").
		AssertProp("invoice.number", "2026010").
		AssertProp("invoice.note", "Website")
	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.name", "Sara").
		AssertProp("books.entries.0.note", "Website").
		AssertProp("books.entries.0.invoice.number", "2026010")
}

func TestInvoicesAndTheirIncomeChangeTogether(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	design := client.Create(factories.InvoiceDesign.For("organization", &organization))
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	invoice := createInvoice(client, &organization, "2026001")
	path := client.Route("invoices.edit", "invoice", invoice.ID)
	incomePath := fmt.Sprintf("/income/%d", invoice.IncomeID)
	client.TravelTo(time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.
		PatchJSON(path, invoiceInput(map[string]any{
			"client_id": acme.ID, "client_name": nil, "amount": 250, "received_on": "2026-04-01",
			"number": "2026002", "invoice_design_id": design.ID,
		})).
		AssertFlash("toast", "Invoice saved").
		AssertRedirect(path)
	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.name", "Acme").
		AssertProp("books.entries.0.amount", 250).
		AssertProp("books.entries.0.received_on", "2026-04-01").
		AssertProp("books.entries.0.invoice.number", "2026002")

	browser.PatchJSON(incomePath, incomeInput(map[string]any{"received_on": "2026-03-01", "amount": 999}))
	browser.Get(path).
		AssertProp("invoice.number", "2026002").
		AssertProp("invoice.invoice_design_id", design.ID).
		AssertProp("invoice.customer.name", "Sara").
		AssertProp("invoice.amount", 999).
		AssertProp("invoice.received_on", "2026-03-01")

	// Every year has its own numbers...
	browser.PatchJSON(incomePath, incomeInput(map[string]any{"received_on": "2027-01-02"}))
	browser.Get(path).AssertProp("invoice.number", "2027001")
}

func TestInvoicesAndTheirIncomeAreDeletedTogether(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	first := createInvoice(client, &organization, "2026001")
	second := createInvoice(client, &organization, "2026002")
	browser := client.ActingAs(&user)

	browser.Delete(fmt.Sprintf("/income/%d", first.IncomeID))
	client.AssertModelMissing(&first).AssertModelExists(&second)

	browser.Delete(client.Route("invoices.edit", "invoice", second.ID)).
		AssertRedirect("/invoices").
		AssertFlash("toast", "Invoice deleted")
	client.AssertDatabaseCount("incomes", 0).AssertDatabaseCount("invoices", 0)
}

func TestInvoicesAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	invoice := createInvoice(client, &organization, "2026001")
	theirs := client.Create(factories.InvoiceDesign.For("organization",
		factories.Organization.State(factories.SelfEmployed).For("user", factories.User)))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/invoices", invoiceInput(nil)).AssertInvalid("number")
	for field, value := range map[string]any{
		"number":            "",
		"invoice_design_id": theirs.ID,
		"client_name":       "",
		"amount":            0,
		"received_on":       "2026-12-03",
	} {
		input := invoiceInput(map[string]any{"number": "2026002", field: value})
		browser.PostJSON("/invoices", input).AssertInvalid(field)
		browser.PatchJSON(client.Route("invoices.edit", "invoice", invoice.ID), input).AssertInvalid(field)
	}
	client.AssertDatabaseCount("incomes", 1).AssertDatabaseCount("invoices", 1)

	// Others may have the same number...
	other := client.Create(factories.User)
	client.ActingAs(&other).PostJSON("/invoices", invoiceInput(nil))
	client.AssertDatabaseCount("invoices", 2)
}

func TestUsersCantSeeOrChangeTheInvoicesOfOthers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", factories.User))
	theirs := createInvoice(client, &organization, "2026001")
	path := client.Route("invoices.edit", "invoice", theirs.ID)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get("/invoices").AssertProp("invoices", []any{})
	browser.Get(path).AssertNotFound()
	browser.PatchJSON(path, invoiceInput(nil)).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&theirs)
}

func TestInvoicesHaveTheDetailsOfTheirClient(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for _, test := range []struct {
		client     models.Client
		identifier string
		address    string
	}{
		{
			models.Client{
				Type: models.Company, Country: "MA",
				Identifiers: db.NewJSON(map[string]string{"rib": "022780000012345678901234", "fiscal_id": "123", "ice": "001234567000089"}),
				Address:     new("12 Rue des Orangers"), City: new("Rabat"), ZipCode: new("10000"),
			},
			"ICE 001234567000089", "12 Rue des Orangers\n10000 Rabat",
		},
		{
			models.Client{
				Type: models.Individual, Country: "US",
				Identifiers: db.NewJSON(map[string]string{"bank_account": "123456789"}),
				City:        new("New York"), State: new("NY"), ZipCode: new("10001"),
			},
			"", "New York, NY 10001",
		},
		{
			models.Client{
				Type: models.Company, Country: "FR",
				Identifiers: db.NewJSON(map[string]string{"vat_number": "FR12345678901"}),
			},
			"FR12345678901", "",
		},
	} {
		saved := client.Create(factories.Client.For("user", &user), func(c *models.Client) {
			c.Type, c.Country, c.Identifiers = test.client.Type, test.client.Country, test.client.Identifiers
			c.Address, c.City, c.State, c.ZipCode = test.client.Address, test.client.City, test.client.State, test.client.ZipCode
			c.Name = "Acme"
			c.Email = new("acme@example.com")
		})
		customer := map[string]any{
			"name": "Acme", "identifier": test.identifier, "address": test.address,
			"country": test.client.Country, "email": "acme@example.com",
		}
		browser.PostJSON("/income", incomeInput(map[string]any{"client_id": saved.ID}))
		browser.Get("/invoices").AssertProp("invoices.0.customer", customer)

		// Invoices have to stay the same for years...
		browser.Delete(client.Route("clients.edit", "client", saved.ID))
		browser.Get("/invoices").AssertProp("invoices.0.customer", customer).AssertProp("invoices.0.client_id", nil)
	}
}

func TestInvoicesGoBackToTheDefaultWithoutTheirDesign(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	design := client.Create(factories.InvoiceDesign.For("organization", &organization))
	invoice := createInvoice(client, &organization, "2026001")
	path := client.Route("invoices.edit", "invoice", invoice.ID)
	browser := client.ActingAs(&user)

	browser.PatchJSON(path, invoiceInput(map[string]any{"invoice_design_id": design.ID})).
		AssertProp("invoice.invoice_design_id", design.ID).
		AssertProp("organization.designs.0.id", design.ID)

	browser.Delete(client.Route("invoice-designs.edit", "design", design.ID))
	browser.Get(path).AssertProp("invoice.invoice_design_id", nil).AssertProp("organization.designs", []any{})
}

func TestSearchFindsInvoices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	income := client.Create(factories.Income.For("organization", &organization), func(i *models.Income) {
		i.ClientName = new("Sara")
		i.Note = new("Website")
	})
	invoice := client.Create(factories.Invoice.For("organization", &organization).For("income", &income))
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "2026001", "Invoices: 2026001, Sara, Mar 10, 2026")
	assertFinds(t, browser, "invoice website", "Invoices: 2026001, Sara, Mar 10, 2026")
	browser.GetJSON("/search?q=2026001").
		AssertJSONPath("7.entries.0.url", fmt.Sprintf("/invoices/%d", invoice.ID))
}

func TestNextInvoiceNumberStartsEveryYearWithOne(t *testing.T) {
	invoice := func(number string, year int) models.Invoice {
		return models.Invoice{Number: number, Income: &models.Income{ReceivedOn: date.Date{Year: year, Month: 1, Day: 1}}}
	}

	for _, test := range []struct {
		invoices []models.Invoice
		want     string
	}{
		{nil, "2027001"},
		{[]models.Invoice{invoice("2026014", 2026)}, "2027001"},
		{[]models.Invoice{invoice("2027001", 2026)}, "2027002"},
		{[]models.Invoice{invoice("F-9", 2027)}, "F-10"},
	} {
		if number := models.NextInvoiceNumber(test.invoices, 2027); number != test.want {
			t.Errorf("the number after %v is %q, want %q", test.invoices, number, test.want)
		}
	}
}
