package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type invoiceExport struct {
	Invoices []struct {
		ID       int64  `json:"id"`
		Number   string `json:"number"`
		IssuedOn string `json:"issued_on"`
		Proforma bool   `json:"proforma"`
	} `json:"invoices"`
	Organization *struct {
		Type string `json:"type"`
	} `json:"organization"`
	Filename string `json:"filename"`
}

// datedInvoice adds a paid invoice, with its income, on a day.
func datedInvoice(client *laraveltest.Client, organization *models.Organization, number, day string) models.Invoice {
	income := createIncome(client, organization, day, 100000)

	return client.Create(factories.Invoice.For(organization, "organization").For(&income, "income"),
		func(i *models.Invoice) {
			i.Number = number
			i.ClientName = income.ClientName
			i.IssuedOn, _ = date.Parse(day)
		})
}

func readExport(response *webtest.Response) invoiceExport {
	return response.JSON[invoiceExport]()
}

func numbersOf(export invoiceExport) []string {
	numbers := make([]string, len(export.Invoices))
	for i, invoice := range export.Invoices {
		numbers[i] = invoice.Number
	}

	return numbers
}

func TestInvoiceExportNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/income/self-employed/2026/invoice-export").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/income/self-employed/2026/invoice-export").AssertRedirect("/email/verify")
}

func TestInvoiceExportHasTheInvoicesOfTheYearByDateAndNumber(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	browser := client.ActingAs(&user)

	datedInvoice(client, &organization, "2026-10", "2026-11-02")
	datedInvoice(client, &organization, "2026-9", "2026-11-02")
	datedInvoice(client, &organization, "2026-2", "2026-02-15")
	datedInvoice(client, &organization, "2026-1", "2026-01-05")
	createProforma(client, &organization, "PF2026001")

	response := browser.Get("/income/self-employed/2026/invoice-export").AssertOK()
	export := readExport(response)

	if got := numbersOf(export); !equal(got, []string{"2026-1", "2026-2", "2026-9", "2026-10"}) {
		t.Errorf("invoices = %v", got)
	}
	for _, invoice := range export.Invoices {
		if invoice.Proforma {
			t.Errorf("%s is a proforma", invoice.Number)
		}
	}
	if export.Organization == nil || export.Organization.Type != "self-employed" {
		t.Errorf("organization = %+v", export.Organization)
	}
	if export.Filename != "invoices-2026.pdf" {
		t.Errorf("filename = %q", export.Filename)
	}
}

func TestInvoiceExportCanBeOneQuarter(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	browser := client.ActingAs(&user)

	datedInvoice(client, &organization, "Q1", "2026-03-31")
	datedInvoice(client, &organization, "Q2-start", "2026-04-01")
	datedInvoice(client, &organization, "Q2-end", "2026-06-30")
	datedInvoice(client, &organization, "Q3", "2026-07-01")
	datedInvoice(client, &organization, "Q4", "2026-12-31")

	for quarter, want := range map[string][]string{
		"1":  {"Q1"},
		"Q2": {"Q2-start", "Q2-end"},
		"3":  {"Q3"},
		"4":  {"Q4"},
	} {
		export := readExport(browser.Get("/income/self-employed/2026/invoice-export?quarter=" + quarter).AssertOK())
		if got := numbersOf(export); !equal(got, want) {
			t.Errorf("quarter %s: invoices = %v, want %v", quarter, got, want)
		}
	}

	export := readExport(browser.Get("/income/self-employed/2026/invoice-export?quarter=4").AssertOK())
	if export.Filename != "invoices-2026-Q4.pdf" {
		t.Errorf("filename = %q", export.Filename)
	}

	browser.Get("/income/self-employed/2026/invoice-export?quarter=5").AssertNotFound()
	browser.Get("/income/self-employed/2026/invoice-export?quarter=abc").AssertNotFound()
	browser.Get("/income/self-employed/2025/invoice-export").AssertNotFound()
}

func TestInvoiceExportLeavesOutOtherOrganizationsAndYears(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	llc := client.Create(factories.Organization.For(&user, "user"))
	other := client.Create(factories.User)
	theirs := client.Create(factories.Organization.State(factories.SelfEmployed).For(&other, "user"))

	datedInvoice(client, &organization, "mine", "2026-05-05")
	datedInvoice(client, &organization, "next-year", "2027-01-05")
	datedInvoice(client, &llc, "llc", "2026-05-06")
	datedInvoice(client, &theirs, "theirs", "2026-05-07")

	export := readExport(client.ActingAs(&user).Get("/income/self-employed/2026/invoice-export").AssertOK())
	if got := numbersOf(export); !equal(got, []string{"mine"}) {
		t.Errorf("invoices = %v", got)
	}

	empty := readExport(client.ActingAs(&other).Get("/income/self-employed/2026/invoice-export?quarter=1").AssertOK())
	if len(empty.Invoices) != 0 {
		t.Errorf("other user sees %v", numbersOf(empty))
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
