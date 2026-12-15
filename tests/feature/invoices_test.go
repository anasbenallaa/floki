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
	input := incomeInput(map[string]any{"number": "PF2026001", "invoice_design_id": ""})
	for key, value := range values {
		input[key] = value
	}

	return input
}

// createInvoice adds one that was paid, with its income.
func createInvoice(client *laraveltest.Client, organization *models.Organization, number string) models.Invoice {
	income := createIncome(client, organization, "2026-03-10", 100000)

	return client.Create(factories.Invoice.For("organization", organization).For("income", &income),
		func(i *models.Invoice) {
			i.Number = number
			i.ClientName = income.ClientName
		})
}

func createProforma(client *laraveltest.Client, organization *models.Organization, number string) models.Invoice {
	return client.Create(factories.Invoice.For("organization", organization), func(i *models.Invoice) {
		i.Number = number
		i.ClientName = new("Sara")
	})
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
		browser.PostJSON("/income", incomeInput(map[string]any{"issued_on": day}))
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
		AssertProp("invoices.0.proforma", false).
		AssertProp("invoices.0.total", 100000).
		AssertProp("invoices.0.issued_on", "2026-11-30").
		AssertProp("invoices.0.lines.0.description", "Website").
		AssertPropMissing("invoices.4").
		AssertProp("organization.type", "self-employed")
	browser.Get("/invoices/create").AssertProp("numbers", map[string]any{
		"proforma": map[string]any{"2026": "PF2026001", "2027": "PF2027001"},
		"invoice":  map[string]any{"2026": "2026004", "2027": "2027002"},
	})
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
		createInvoice(client, &organization, test.number)
		browser.PostJSON("/income", incomeInput(nil)).AssertFlash("toast", "Income added with invoice "+test.next)
	}

	// Proformas count on their own...
	createProforma(client, &organization, "2026011")
	browser.PostJSON("/income", incomeInput(nil)).AssertFlash("toast", "Income added with invoice 2026012")

	client.AssertDatabaseCount("invoices", 10)
	client.AssertDatabaseHas("invoices", db.Values{"organization_id": organization.ID, "number": "INV-2026-100"})
}

func TestProformasHaveNumbersOfTheirOwn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	createInvoice(client, &organization, "2026001")
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/invoices", invoiceInput(map[string]any{"number": "PF2026007"}))

	browser.Get("/invoices/create").
		AssertProp("numbers.proforma.2026", "PF2026008").
		AssertProp("numbers.invoice.2026", "2026002")
}

func TestNewInvoicesAreProformasWithoutIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/invoices", invoiceInput(map[string]any{
		"lines": []any{line("Website", 1, 700000), line("Hosting, per month", 12, 25000)},
	})).
		AssertFlash("toast", "Proforma created").
		AssertInertia("invoices/Edit").
		AssertProp("invoice.number", "PF2026001").
		AssertProp("invoice.proforma", true).
		AssertProp("invoice.customer.name", "Sara").
		AssertProp("invoice.issued_on", "2026-03-10").
		AssertProp("invoice.lines.1", line("Hosting, per month", 12, 25000)).
		AssertProp("invoice.total", 1000000)

	client.AssertDatabaseCount("incomes", 0)
	browser.Get("/income/self-employed/2026").AssertPropMissing("books.entries.0")
}

func TestPaidProformasBecomeInvoicesWithTheirIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	createInvoice(client, &organization, "2026004")
	proforma := createProforma(client, &organization, "PF2026001")
	path := client.Route("invoices.edit", "invoice", proforma.ID)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON(path+"/confirmation", map[string]any{"paid_on": "2026-11-20"}).
		AssertRedirect(path).
		AssertFlash("toast", "Confirmed as invoice 2026005")
	browser.Get(path).
		AssertProp("invoice.number", "2026005").
		AssertProp("invoice.proforma", false).
		AssertProp("invoice.issued_on", "2026-11-20")
	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.1.name", "Sara").
		AssertProp("books.entries.1.amount", 100000).
		AssertProp("books.entries.1.received_on", "2026-11-20").
		AssertProp("books.entries.1.note", "Website").
		AssertProp("books.entries.1.invoice.number", "2026005")

	// It's paid once...
	browser.PostJSON(path+"/confirmation", map[string]any{"paid_on": "2026-11-21"}).AssertNotFound()
	client.AssertDatabaseCount("incomes", 2)
}

func TestConfirmationsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	proforma := createProforma(client, &organization, "PF2026001")
	other := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", factories.User))
	theirs := createProforma(client, &other, "PF2026001")
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	for _, day := range []string{"", "2025-12-31", "2026-12-03"} {
		browser.PostJSON(client.Route("invoices.edit", "invoice", proforma.ID)+"/confirmation",
			map[string]any{"paid_on": day}).AssertInvalid("paid_on")
	}
	browser.PostJSON(client.Route("invoices.edit", "invoice", theirs.ID)+"/confirmation",
		map[string]any{"paid_on": "2026-11-20"}).AssertNotFound()

	client.AssertDatabaseCount("incomes", 0)
}

func TestInvoicesAndTheirIncomeChangeTogether(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	design := client.Create(factories.InvoiceDesign.For("organization", &organization))
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	invoice := createInvoice(client, &organization, "2026001")
	path := client.Route("invoices.edit", "invoice", invoice.ID)
	incomePath := fmt.Sprintf("/income/%d", *invoice.IncomeID)
	client.TravelTo(time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.
		PatchJSON(path, invoiceInput(map[string]any{
			"client_id": acme.ID, "client_name": nil, "issued_on": "2026-04-01",
			"lines":  []any{line("Logo", 1, 200), line("Fonts", 2, 25)},
			"number": "2026002", "invoice_design_id": design.ID,
		})).
		AssertFlash("toast", "Invoice saved").
		AssertRedirect(path)
	browser.Get("/income/self-employed/2026").
		AssertProp("books.entries.0.name", "Acme").
		AssertProp("books.entries.0.amount", 250).
		AssertProp("books.entries.0.received_on", "2026-04-01").
		AssertProp("books.entries.0.note", "Logo, Fonts").
		AssertProp("books.entries.0.invoice.number", "2026002")

	browser.PatchJSON(incomePath, incomeInput(map[string]any{"issued_on": "2026-03-01", "lines": []any{line("Logo", 1, 999)}}))
	browser.Get(path).
		AssertProp("invoice.number", "2026002").
		AssertProp("invoice.invoice_design_id", design.ID).
		AssertProp("invoice.customer.name", "Sara").
		AssertProp("invoice.total", 999).
		AssertProp("invoice.lines", []any{line("Logo", 1, 999)}).
		AssertProp("invoice.issued_on", "2026-03-01")

	// Every year has its own numbers...
	browser.PatchJSON(incomePath, incomeInput(map[string]any{"issued_on": "2027-01-02"}))
	browser.Get(path).AssertProp("invoice.number", "2027001")
}

func TestPaidInvoicesGetTheNumberOfTheYearTheyMoveTo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	moved := createInvoice(client, &organization, "2026001")
	written := createInvoice(client, &organization, "2026002")
	client.TravelTo(time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	// The invoices page does what the income page does: each year counts its own...
	path := client.Route("invoices.edit", "invoice", moved.ID)
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026001", "issued_on": "2027-01-02"})).
		AssertRedirect(path)
	client.AssertDatabaseHas("invoices", db.Values{"id": moved.ID, "number": "2027001", "issued_on": "2027-01-02"})
	client.AssertDatabaseHas("incomes", db.Values{"id": *moved.IncomeID, "received_on": "2027-01-02"})

	// ...unless the user wrote a number of their own.
	path = client.Route("invoices.edit", "invoice", written.ID)
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "FA-7", "issued_on": "2027-01-03"})).
		AssertRedirect(path)
	client.AssertDatabaseHas("invoices", db.Values{"id": written.ID, "number": "FA-7", "issued_on": "2027-01-03"})

	// Staying in the same year keeps the number.
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "FA-7", "issued_on": "2027-01-04"})).
		AssertRedirect(path)
	client.AssertDatabaseHas("invoices", db.Values{"id": written.ID, "number": "FA-7", "issued_on": "2027-01-04"})
}

func TestProformasChangeWithoutIncome(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	proforma := createProforma(client, &organization, "PF2026001")
	path := client.Route("invoices.edit", "invoice", proforma.ID)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "PF2026002", "lines": []any{line("Logo", 3, 100)}})).
		AssertFlash("toast", "Proforma saved")
	browser.Get(path).
		AssertProp("invoice.number", "PF2026002").
		AssertProp("invoice.proforma", true).
		AssertProp("invoice.total", 300)
	client.AssertDatabaseCount("incomes", 0)
}

func TestInvoicesAndTheirIncomeAreDeletedTogether(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	first := createInvoice(client, &organization, "2026001")
	second := createInvoice(client, &organization, "2026002")
	proforma := createProforma(client, &organization, "PF2026001")
	browser := client.ActingAs(&user)

	browser.Delete(fmt.Sprintf("/income/%d", *first.IncomeID))
	client.AssertModelMissing(&first).AssertModelExists(&second)

	browser.Delete(client.Route("invoices.edit", "invoice", second.ID)).
		AssertRedirect("/invoices").
		AssertFlash("toast", "Invoice deleted")
	client.AssertDatabaseCount("incomes", 0).AssertModelExists(&proforma)

	browser.Delete(client.Route("invoices.edit", "invoice", proforma.ID)).AssertFlash("toast", "Proforma deleted")
	client.AssertDatabaseCount("invoices", 0)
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

	browser.PostJSON("/invoices", invoiceInput(map[string]any{"number": "2026001"})).AssertInvalid("number")
	for field, value := range map[string]any{
		"number":            "",
		"invoice_design_id": theirs.ID,
		"client_name":       "",
		"lines":             []any{},
		"issued_on":         "2026-12-03",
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
			"country": test.client.Country, "email": "acme@example.com", "siret": "",
			"vat_number": test.client.Identifiers.V["vat_number"],
		}
		browser.PostJSON("/income", incomeInput(map[string]any{"client_id": saved.ID}))
		browser.PostJSON("/invoices", invoiceInput(map[string]any{"client_id": saved.ID, "number": fmt.Sprintf("PF%d", saved.ID)}))
		browser.Get("/invoices").AssertProp("invoices.0.customer", customer).AssertProp("invoices.1.customer", customer)

		// Invoices have to stay the same for years...
		browser.Delete(client.Route("clients.edit", "client", saved.ID))
		browser.Get("/invoices").
			AssertProp("invoices.0.customer", customer).
			AssertProp("invoices.0.client_id", nil).
			AssertProp("invoices.1.customer", customer).
			AssertProp("invoices.1.client_id", nil)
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
	invoice := createInvoice(client, &organization, "2026001")
	createProforma(client, &organization, "PF2026009")
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "2026001", "Invoices: 2026001, "+*invoice.ClientName+", Mar 10, 2026")
	assertFinds(t, browser, "invoice website proforma", "Invoices: PF2026009, Sara, Mar 10, 2026")
	browser.GetJSON("/search?q=2026001").
		AssertJSONPath("8.entries.0.url", fmt.Sprintf("/invoices/%d", invoice.ID))
}

func TestNextInvoiceNumberStartsEveryYearWithOne(t *testing.T) {
	invoice := func(number string, year int) models.Invoice {
		return models.Invoice{Number: number, IncomeID: new(int64(1)), IssuedOn: date.Date{Year: year, Month: 1, Day: 1}}
	}
	proforma := func(number string, year int) models.Invoice {
		return models.Invoice{Number: number, IssuedOn: date.Date{Year: year, Month: 1, Day: 1}}
	}

	for _, test := range []struct {
		invoices []models.Invoice
		proforma bool
		want     string
	}{
		{nil, false, "2027001"},
		{nil, true, "PF2027001"},
		{[]models.Invoice{invoice("2026014", 2026)}, false, "2027001"},
		{[]models.Invoice{invoice("2027001", 2026)}, false, "2027002"},
		{[]models.Invoice{invoice("F-9", 2027)}, false, "F-10"},
		{[]models.Invoice{invoice("F-9", 2027), proforma("P-3", 2027)}, false, "F-10"},
		{[]models.Invoice{invoice("F-9", 2027), proforma("P-3", 2027)}, true, "P-4"},
	} {
		if number := models.NextInvoiceNumber(test.invoices, test.proforma, 2027); number != test.want {
			t.Errorf("the number after %v is %q, want %q", test.invoices, number, test.want)
		}
	}
}

func TestDeclaredQuartersLockTheirInvoices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	invoice := createInvoice(client, &organization, "2026001")
	proforma := createProforma(client, &organization, "PF2026001")
	path := client.Route("invoices.edit", "invoice", invoice.ID)
	incomePath := fmt.Sprintf("/income/%d", *invoice.IncomeID)
	confirmPath := client.Route("invoices.edit", "invoice", proforma.ID) + "/confirmation"
	const message = "This quarter is declared. Remove the declaration to add or change income."
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PutJSON("/income/declarations/2026/1", map[string]any{"declared_on": "2026-04-02"}).AssertValid()
	browser.Get(path).AssertProp("invoice.locked", true)

	browser.PatchJSON(path, invoiceInput(map[string]any{
		"number": "2026001", "issued_on": "2026-03-12", "lines": []any{line("Logo", 1, 200)},
	})).AssertInvalidMessage("issued_on", message)
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026001", "issued_on": "2026-11-12"})).
		AssertInvalidMessage("issued_on", message)
	browser.PatchJSON(incomePath, incomeInput(map[string]any{"issued_on": "2026-11-12"})).
		AssertInvalidMessage("issued_on", message)
	browser.Delete(path).AssertInvalidMessage("issued_on", message)
	browser.PostJSON(confirmPath, map[string]any{"paid_on": "2026-03-20"}).
		AssertInvalidMessage("paid_on", message)

	client.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "issued_on": "2026-03-10", "number": "2026001"})
	client.AssertDatabaseHas("incomes", db.Values{"id": *invoice.IncomeID, "amount": 100000, "received_on": "2026-03-10"})
	client.AssertModelExists(&proforma)

	// A proforma has no income yet, so it can still change; confirming in an open quarter still works...
	browser.PatchJSON(client.Route("invoices.edit", "invoice", proforma.ID),
		invoiceInput(map[string]any{"number": "PF2026002", "lines": []any{line("Logo", 1, 200)}})).
		AssertFlash("toast", "Proforma saved")
	browser.PostJSON(confirmPath, map[string]any{"paid_on": "2026-11-20"}).
		AssertFlash("toast", "Confirmed as invoice 2026002")

	browser.Delete("/income/declarations/2026/1").AssertRedirect("/income/self-employed/2026?quarter=1")
	browser.Get(path).AssertProp("invoice.locked", false)
	browser.PatchJSON(path, invoiceInput(map[string]any{
		"number": "2026001", "issued_on": "2026-03-12", "lines": []any{line("Logo", 1, 200)},
	})).AssertFlash("toast", "Invoice saved")
	browser.Delete(path).AssertFlash("toast", "Invoice deleted")
	client.AssertDatabaseMissing("invoices", db.Values{"id": invoice.ID})
}
