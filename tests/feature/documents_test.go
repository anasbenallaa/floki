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
		AssertProp("documents.1.year", 2026)

	document, err := model.Query[models.Document]().WhereEq("type", models.EINLetter).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := client.Route("documents.show", "document", document.ID)
	client.ActingAs(&user).Get(path).AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", "inline; filename*=utf-8''Caf%C3%A9%20letter.pdf")
	client.ActingAs(&user).Delete(path).AssertRedirect("/settings/llc")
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

func TestUsersCannotReachTheDocumentsOfOthers(t *testing.T) {
	client := tests.New(t)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &owner))
	document := client.Create(factories.Document.For("organization", &organization))
	path := client.Route("documents.show", "document", document.ID)

	client.ActingAs(&stranger).Get(path).AssertNotFound()
	client.ActingAs(&stranger).Delete(path).AssertNotFound()
	client.ActingAs(&stranger).Get("/settings/llc").AssertProp("documents", []any{})
	client.NewBrowser().Get(path).AssertRedirect("/login")
	client.AssertModelExists(&document)
}
