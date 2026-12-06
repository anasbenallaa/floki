package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var letter = webtest.File{Field: "file", Name: "scan.pdf", Content: []byte("%PDF-1.7\n%%EOF")}

var llcDocumentTypes = []any{
	map[string]any{"value": "articles", "label": "Articles of Organization"},
	map[string]any{"value": "ein_letter", "label": "EIN letter (CP 575)"},
	map[string]any{"value": "form_5472", "label": "Filed Form 5472 / 1120"},
	map[string]any{"value": "annual_report", "label": "Wyoming Annual Report"},
	map[string]any{"value": "other", "label": "Other"},
}

var selfEmployedDocumentTypes = []any{
	map[string]any{"value": "ae_attestation", "label": "Attestation auto-entrepreneur (AE)"},
	map[string]any{"value": "cnss_attestation", "label": "Attestation CNSS"},
	map[string]any{"value": "other", "label": "Other"},
}

func TestUsersCanAddOpenAndDeleteDocuments(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Upload("/settings/llc/documents", url.Values{"type": {"ein_letter"}, "year": {"2026"}, "title": {"Café letter"}}, letter).
		AssertValid().AssertRedirect("/settings/llc")
	client.ActingAs(&user).
		Upload("/settings/llc/documents", url.Values{"type": {"articles"}, "year": {""}, "title": {""}}, letter).
		AssertValid().AssertRedirect("/settings/llc")
	client.AssertDatabaseHas("documents", db.Values{"title": "Articles of Organization", "year": nil})

	client.ActingAs(&user).Get("/settings/llc").
		AssertProp("documents.0.title", "Articles of Organization").
		AssertProp("documents.1.year", 2026).
		AssertProp("documentTypes", llcDocumentTypes)

	document, err := model.Query[models.Document]().WhereEq("type", models.EINLetter).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := client.Route("documents.show", "organization", "llc", "document", document.ID)
	client.ActingAs(&user).Get(path).AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", "inline; filename*=utf-8''Caf%C3%A9%20letter.pdf")
	client.ActingAs(&user).Delete(path).AssertRedirect("/settings/llc")
	client.AssertModelMissing(&document)
	client.Disk("local").AssertMissing(document.Path)
}

func TestUsersCanAddOpenAndDeleteSelfEmployedDocuments(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Upload("/settings/self-employed/documents", url.Values{"type": {"ae_attestation"}, "year": {"2026"}, "title": {""}}, letter).
		AssertValid().AssertRedirect("/settings/self-employed")
	client.ActingAs(&user).
		Upload("/settings/self-employed/documents", url.Values{"type": {"cnss_attestation"}, "year": {""}, "title": {"CNSS 2025"}}, letter).
		AssertValid().AssertRedirect("/settings/self-employed")
	client.AssertDatabaseHas("documents", db.Values{"title": "Attestation auto-entrepreneur (AE)", "year": 2026, "type": "ae_attestation"})
	client.AssertDatabaseHas("documents", db.Values{"title": "CNSS 2025", "year": nil, "type": "cnss_attestation"})

	client.ActingAs(&user).Get("/settings/self-employed").
		AssertInertia("settings/SelfEmployed").
		AssertProp("documents.0.title", "CNSS 2025").
		AssertProp("documents.1.year", 2026).
		AssertProp("documentTypes", selfEmployedDocumentTypes)

	document, err := model.Query[models.Document]().WhereEq("type", models.AEAttestation).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := client.Route("documents.show", "organization", "self-employed", "document", document.ID)
	client.ActingAs(&user).Get(path).AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", `inline; filename="Attestation auto-entrepreneur (AE).pdf"`)
	client.ActingAs(&user).Delete(path).AssertRedirect("/settings/self-employed")
	client.AssertModelMissing(&document)
	client.Disk("local").AssertMissing(document.Path)
}

func TestDocumentsAreChecked(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	page := webtest.File{Field: "file", Name: "letter.pdf", Content: []byte("<html><script></script></html>")}

	client.ActingAs(&user).
		Upload("/settings/llc/documents", url.Values{"type": {"diary"}, "year": {"26"}}, page).
		AssertInvalid("type", "year", "file")
	client.ActingAs(&user).
		Upload("/settings/llc/documents", url.Values{"type": {"other"}}).
		AssertInvalid("file")
	client.AssertDatabaseCount("documents", 0)
}

func TestDocumentsMustMatchTheOrganization(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Upload("/settings/llc/documents", url.Values{"type": {"ae_attestation"}, "year": {"2026"}}, letter).
		AssertInvalid("type")
	client.ActingAs(&user).
		Upload("/settings/llc/documents", url.Values{"type": {"cnss_attestation"}}, letter).
		AssertInvalid("type")
	client.ActingAs(&user).
		Upload("/settings/self-employed/documents", url.Values{"type": {"ein_letter"}, "year": {"2026"}}, letter).
		AssertInvalid("type")
	client.ActingAs(&user).
		Upload("/settings/self-employed/documents", url.Values{"type": {"articles"}}, letter).
		AssertInvalid("type")
	client.ActingAs(&user).
		Upload("/settings/self-employed/documents", url.Values{"type": {"annual_report"}}, letter).
		AssertInvalid("type")
	// Other is a type of both...
	client.ActingAs(&user).
		Upload("/settings/self-employed/documents", url.Values{"type": {"other"}, "title": {"Lease"}}, letter).
		AssertValid().AssertRedirect("/settings/self-employed")
	client.AssertDatabaseCount("documents", 1)
}

func TestDocumentsCannotBeOpenedOnTheOtherOrganization(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	llc := client.Create(factories.Organization.For("user", &user))
	selfEmployed := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	llcDocument := client.Create(factories.Document.For("organization", &llc))
	seDocument := client.Create(factories.Document.For("organization", &selfEmployed), func(d *models.Document) {
		d.Type = models.CNSSAttestation
		d.Title = "CNSS"
	})

	browser := client.ActingAs(&user)
	browser.Get(client.Route("documents.show", "organization", "self-employed", "document", llcDocument.ID)).AssertNotFound()
	browser.Delete(client.Route("documents.show", "organization", "self-employed", "document", llcDocument.ID)).AssertNotFound()
	browser.Get(client.Route("documents.show", "organization", "llc", "document", seDocument.ID)).AssertNotFound()
	browser.Get("/settings/partnership/documents/1").AssertNotFound()
}

func TestUsersCannotReachTheDocumentsOfOthers(t *testing.T) {
	client := tests.New(t)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &owner))
	document := client.Create(factories.Document.For("organization", &organization))
	path := client.Route("documents.show", "organization", "llc", "document", document.ID)

	client.ActingAs(&stranger).Get(path).AssertNotFound()
	client.ActingAs(&stranger).Delete(path).AssertNotFound()
	client.ActingAs(&stranger).Get("/settings/llc").AssertProp("documents", []any{})
	client.NewBrowser().Get(path).AssertRedirect("/login")
	client.AssertModelExists(&document)
}
