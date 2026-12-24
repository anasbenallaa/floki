package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const payerNote = "Cette facture est établie au nom de Youssef Azziz. Le montant a été versé depuis le compte " +
	"bancaire d'une autre personne, identifiant bancaire 345678765432345676543, pour le compte de Youssef Azziz."

func TestInvoicesHaveNoNoteUnlessOneIsWritten(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	// An invoice from before there was a note...
	existing := createInvoice(client, &organization, "2026001")
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get(client.Route("invoices.edit", "invoice", existing.ID)).
		AssertInertia("invoices/Edit").
		AssertProp("invoice.note", nil).
		AssertProp("invoice.number", "2026001")

	browser.PostJSON("/invoices", invoiceInput(nil)).AssertFlash("toast", "Proforma created")
	browser.PostJSON("/invoices", invoiceInput(map[string]any{"number": "PF2026002", "note": "   "})).
		AssertFlash("toast", "Proforma created")
	browser.PostJSON("/income", incomeInput(nil))

	client.AssertDatabaseCount("invoices", 4)
	client.AssertDatabaseMissing("invoices", db.Values{"note": ""})
	invoices, err := model.Query[models.Invoice]().WhereNotNull("note").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(invoices) != 0 {
		t.Errorf("%d invoices have a note, want none", len(invoices))
	}
	browser.Get("/invoices").AssertProp("invoices.0.note", nil).AssertPropMissing("invoices.4")
}

func TestANoteIsSavedOnTheInvoicesThatGetOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	other := createInvoice(client, &organization, "2026001")
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PostJSON("/invoices", invoiceInput(map[string]any{"note": "  " + payerNote})).
		AssertFlash("toast", "Proforma created")
	proforma, err := model.Query[models.Invoice]().WhereEq("number", "PF2026001").First(client.Context())
	if err != nil {
		t.Fatalf("proforma: %v, %v", proforma, err)
	}
	path := client.Route("invoices.edit", "invoice", proforma.ID)
	browser.Get(path).
		AssertProp("invoice.note", payerNote).
		AssertProp("invoice.customer.name", "Sara")

	// Confirming keeps the note, and so does saving without sending it...
	browser.PostJSON(path+"/confirmation", map[string]any{"paid_on": "2026-11-20"}).
		AssertFlash("toast", "Confirmed as invoice 2026002")
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026002"})).AssertFlash("toast", "Invoice saved")
	browser.Get(path).AssertProp("invoice.note", payerNote)

	proforma, err = model.Query[models.Invoice]().WhereEq("id", proforma.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Changing the income of the invoice from the income page leaves the note alone...
	browser.PatchJSON(fmt.Sprintf("/income/%d", *proforma.IncomeID), incomeInput(map[string]any{"issued_on": "2026-11-21"}))
	browser.Get(path).AssertProp("invoice.note", payerNote)

	// The other invoice stays without one...
	browser.Get(client.Route("invoices.edit", "invoice", other.ID)).AssertProp("invoice.note", nil)

	// The note can be changed, and cleared again...
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026002", "note": "Payé par un tiers."})).
		AssertFlash("toast", "Invoice saved")
	browser.Get(path).AssertProp("invoice.note", "Payé par un tiers.")
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026002", "note": nil})).
		AssertFlash("toast", "Invoice saved")
	browser.Get(path).AssertProp("invoice.note", nil)
	client.AssertDatabaseHas("invoices", db.Values{"id": proforma.ID, "note": nil, "number": "2026002"})

	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026002", "note": strings.Repeat("a", 2001)})).
		AssertInvalid("note")
}

func TestDeclaredQuartersLockTheNoteOfTheirInvoices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	invoice := createInvoice(client, &organization, "2026001")
	path := client.Route("invoices.edit", "invoice", invoice.ID)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.PutJSON("/income/declarations/2026/1", map[string]any{"declared_on": "2026-04-02"}).AssertValid()
	browser.PatchJSON(path, invoiceInput(map[string]any{"number": "2026001", "note": payerNote})).
		AssertInvalidMessage("issued_on", "This quarter is declared. Remove the declaration to add or change income.")
	client.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "note": nil})
}
