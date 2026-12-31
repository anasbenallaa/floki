package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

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

func exportsOf(t *testing.T, client *laraveltest.Client) []models.InvoiceExport {
	t.Helper()

	exports, err := model.Query[models.InvoiceExport]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return exports
}

func alertsOf(t *testing.T, client *laraveltest.Client) []models.Alert {
	t.Helper()

	alerts, err := model.Query[models.Alert]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return alerts
}

func fingerprintOf(t *testing.T, client *laraveltest.Client, organization *models.Organization, quarter int) string {
	t.Helper()

	invoices, err := actions.FindExportInvoices(client.Context(), organization, 2026, quarter)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := actions.InvoiceExportFingerprint(client.Context(), organization, invoices)
	if err != nil {
		t.Fatal(err)
	}

	return fingerprint
}

func TestInvoiceExportNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Post("/income/self-employed/2026/invoice-export", nil).AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Post("/income/self-employed/2026/invoice-export", nil).AssertRedirect("/email/verify")
	client.AssertDatabaseCount("invoice_exports", 0)
}

func TestInvoiceExportIsQueuedOncePerPeriod(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	browser := client.ActingAs(&user)

	datedInvoice(client, &organization, "2026-1", "2026-02-15")
	datedInvoice(client, &organization, "2026-2", "2026-11-02")
	createProforma(client, &organization, "PF2026001")

	browser.WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()
	browser.WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()
	browser.WithoutRedirects().Post("/income/self-employed/2026/invoice-export", nil).AssertFound()

	exports := exportsOf(t, client)
	if len(exports) != 2 {
		t.Fatalf("exports = %d, want 2", len(exports))
	}
	if exports[0].Quarter != 4 || exports[0].Status != models.InvoiceExportPending || exports[0].Filename != "invoices-2026-Q4.pdf" {
		t.Errorf("first export = %+v", exports[0])
	}
	if exports[1].Quarter != 0 || exports[1].Filename != "invoices-2026.pdf" {
		t.Errorf("second export = %+v", exports[1])
	}

	browser.Post("/income/self-employed/2026/invoice-export?quarter=5", nil).AssertNotFound()
	browser.Post("/income/self-employed/2025/invoice-export", nil).AssertNotFound()
}

func TestInvoiceExportOfAPeriodWithoutInvoicesIsNotQueued(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))

	createProforma(client, &organization, "PF2026001")
	datedInvoice(client, &organization, "2026-1", "2026-02-15")

	client.ActingAs(&user).WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()
	client.AssertDatabaseCount("invoice_exports", 0)
}

func TestInvoiceExportDownloadIsOnlyForItsOrganization(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	other := client.Create(factories.User)
	client.Create(factories.Organization.State(factories.SelfEmployed).For(&other, "user"))

	path := "invoice-exports/1/abc.pdf"
	if err := storage.Put(client.Context(), path, []byte("%PDF-1.7 test")); err != nil {
		t.Fatal(err)
	}
	export := models.InvoiceExport{
		OrganizationID: organization.ID,
		UserID:         user.ID,
		Year:           2026,
		Quarter:        4,
		Status:         models.InvoiceExportReady,
		Path:           &path,
		Filename:       "invoices-2026-Q4.pdf",
	}
	if err := model.Create(client.Context(), &export); err != nil {
		t.Fatal(err)
	}
	url := "/income/invoice-exports/" + itoa(export.ID)

	client.Get(url).AssertRedirect("/login")
	client.ActingAs(&other).Get(url).AssertNotFound()

	response := client.ActingAs(&user).Get(url).AssertOK()
	response.AssertHeader("Content-Disposition", "attachment; filename=\"invoices-2026-Q4.pdf\"")
	if response.Body != "%PDF-1.7 test" {
		t.Errorf("body = %q", response.Body)
	}
}

func TestInvoiceExportReusesAPDFThatWasMadeBefore(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	datedInvoice(client, &organization, "2026-1", "2026-11-02")

	fingerprint := fingerprintOf(t, client, &organization, 4)
	path := actions.InvoiceExportPath(organization.ID, fingerprint)
	if err := storage.Put(client.Context(), path, []byte("%PDF-1.7 cached")); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()

	exports := exportsOf(t, client)
	if len(exports) != 1 || exports[0].Status != models.InvoiceExportReady || exports[0].Path == nil || *exports[0].Path != path {
		t.Fatalf("exports = %+v", exports)
	}
	alerts := alertsOf(t, client)
	if len(alerts) != 1 || alerts[0].Title != "Invoices PDF ready — 2026 (Q4)" || alerts[0].URL != "/income/invoice-exports/"+itoa(exports[0].ID) {
		t.Errorf("alerts = %+v", alerts)
	}
}

func TestInvoiceExportIsMadeAgainWhenAnInvoiceChanges(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	invoice := datedInvoice(client, &organization, "2026-1", "2026-11-02")

	fingerprint := fingerprintOf(t, client, &organization, 4)
	if err := storage.Put(client.Context(), actions.InvoiceExportPath(organization.ID, fingerprint), []byte("%PDF-1.7 cached")); err != nil {
		t.Fatal(err)
	}

	if _, err := model.Query[models.Invoice]().WhereEq("id", invoice.ID).
		Update(client.Context(), db.Values{"note": "Changed", "updated_at": invoice.UpdatedAt.AddDate(0, 0, 1)}); err != nil {
		t.Fatal(err)
	}
	if fingerprintOf(t, client, &organization, 4) == fingerprint {
		t.Fatal("the fingerprint didn't change")
	}

	client.ActingAs(&user).WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()

	exports := exportsOf(t, client)
	if len(exports) != 1 || exports[0].Status != models.InvoiceExportPending {
		t.Fatalf("exports = %+v", exports)
	}
	client.AssertDatabaseCount("alerts", 0)
}

func TestInvoiceExportThatFailsTellsTheUser(t *testing.T) {
	t.Setenv("CHROME_PATH", "/nonexistent/chrome")
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	datedInvoice(client, &organization, "2026-1", "2026-11-02")

	client.ActingAs(&user).WithoutRedirects().Post("/income/self-employed/2026/invoice-export?quarter=4", nil).AssertFound()

	for range 2 {
		if err := actions.ProcessInvoiceExports(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	exports := exportsOf(t, client)
	if len(exports) != 1 || exports[0].Status != models.InvoiceExportFailed || exports[0].Attempts != 2 {
		t.Fatalf("exports = %+v", exports)
	}
	alerts := alertsOf(t, client)
	if len(alerts) != 1 || alerts[0].Title != "Invoices PDF failed — 2026 (Q4)" {
		t.Errorf("alerts = %+v", alerts)
	}
}

func TestInvoiceExportPrintPageNeedsItsToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	token := "secret-token"
	hash := actions.HashExportToken(token)
	export := models.InvoiceExport{
		OrganizationID: organization.ID,
		UserID:         user.ID,
		Year:           2026,
		Status:         models.InvoiceExportProcessing,
		TokenHash:      &hash,
		Filename:       "invoices-2026.pdf",
	}
	if err := model.Create(client.Context(), &export); err != nil {
		t.Fatal(err)
	}
	url := "/internal/invoice-exports/" + itoa(export.ID)

	client.Get(url).AssertNotFound()
	client.Get(url + "?token=wrong").AssertNotFound()
	client.Get(url + "?token=" + token).AssertOK()
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
