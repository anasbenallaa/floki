package feature_test

import (
	"fmt"
	"maps"
	"net/url"
	"path"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanUpdateTheirSelfEmployedOrganization(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	details := db.Values{
		"name":       "Atlas Studio",
		"profession": "Software engineer",
		"ice":        "001234567000089",
		"fiscal_id":  "12345678",
		"cnss":       "1234567",
		"patente":    "12345678",
		"phone":      "+212 600 000 000",
		"email":      "hello@atlas.example",
		"address":    "12 Rue des Orangers",
		"city":       "Meknes",
		"zip_code":   "50000",
	}

	client.ActingAs(&user).Get("/settings/self-employed").AssertOK().
		AssertInertia("settings/SelfEmployed").
		AssertProp("organization.name", nil)
	client.ActingAs(&user).PatchJSON("/settings/self-employed", details).AssertRedirect("/settings/self-employed")
	client.ActingAs(&user).Get("/settings/self-employed").AssertProp("organization.ice", "001234567000089")

	maps.Copy(details, db.Values{"user_id": user.ID, "type": "self-employed"})
	client.AssertDatabaseHas("organizations", details).AssertDatabaseCount("organizations", 1)
}

func TestUsersCanUpdateTheirLLC(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	details := db.Values{
		"name":              "Example LLC",
		"ein":               "12-3456789",
		"formed_on":         "2026-09-16",
		"wyoming_filing_id": "2026-002082558",
		"state":             "WY",
		"fiscal_year_end":   "12-31",
		"address":           "1 Main St, Ste R",
		"city":              "Sheridan",
		"zip_code":          "82801",
		"agent_name":        "Example Agents Inc",
		"agent_renews_on":   "2027-09-16",
		"agent_address":     "2 Main St\nSheridan",
		"owner_name":        "Sam Doe",
		"owner_country":     "MA",
		"owner_tax_id":      "12345678",
		"owner_tin":         "",
		"owner_address":     "12 Rue des Orangers",
	}

	client.ActingAs(&user).PatchJSON("/settings/llc", details).AssertRedirect("/settings/llc")
	client.ActingAs(&user).Get("/settings/llc").AssertOK().
		AssertInertia("settings/LLC").
		AssertProp("organization.formed_on", "2026-09-16").
		AssertProp("organization.wyoming_filing_id", "2026-002082558").
		AssertProp("annualReport.year", 2027).
		AssertProp("annualReport.due_on", "2027-09-01").
		AssertProp("filings.0.deadline", "form_5472").
		AssertProp("filings.1.deadline", "annual_report").
		AssertProp("filings.1.due_on", "2027-09-01").
		AssertProp("organization.state", "WY").
		AssertProp("organization.agent_renews_on", "2027-09-16").
		AssertProp("organization.owner_tin", nil)

	maps.Copy(details, db.Values{"user_id": user.ID, "type": "llc", "owner_tin": nil})
	client.AssertDatabaseHas("organizations", details).AssertDatabaseCount("organizations", 1)
}

func TestOrganizationDetailsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PatchJSON("/settings/self-employed", db.Values{
			"name": "", "ice": "123", "fiscal_id": "12A", "cnss": "x", "patente": "x", "email": "atlas", "zip_code": "5",
		}).
		AssertInvalid("name", "ice", "fiscal_id", "cnss", "patente", "email", "zip_code")
	client.ActingAs(&user).
		PatchJSON("/settings/llc", db.Values{
			"name": "", "ein": "123456789", "formed_on": "soon", "state": "Wyoming",
			"fiscal_year_end": "02-31", "zip_code": "828", "owner_country": "Morocco",
			"wyoming_filing_id": strings.Repeat("1", 51),
		}).
		AssertInvalid("name", "ein", "formed_on", "state", "fiscal_year_end", "zip_code", "owner_country", "wyoming_filing_id")
	client.AssertDatabaseCount("organizations", 0)
}

func TestOrganizationsKeepTheirImages(t *testing.T) {
	for _, path := range []string{"/settings/self-employed", "/settings/llc"} {
		t.Run(path, func(t *testing.T) {
			client := tests.New(t, laraveltest.FakeDisk())
			user := client.Create(factories.User)
			disk := client.Disk("local")

			saveImages(t, client, &user, path, nil, "logo", "signature", "stamp")
			first := onlyOrganization(t, client)
			disk.AssertExists(*first.LogoPath).AssertExists(*first.SignaturePath).AssertExists(*first.StampPath)

			saveImages(t, client, &user, path, nil, "signature")
			second := onlyOrganization(t, client)
			disk.AssertExists(*first.LogoPath).AssertExists(*second.SignaturePath).AssertMissing(*first.SignaturePath)

			saveImages(t, client, &user, path, url.Values{"remove_signature": {"1"}, "remove_stamp": {"1"}, "remove_logo": {"0"}})
			disk.AssertExists(*first.LogoPath).AssertMissing(*second.SignaturePath).AssertMissing(*first.StampPath)
			client.AssertDatabaseHas("organizations", db.Values{"logo_path": *first.LogoPath, "signature_path": nil, "stamp_path": nil})
		})
	}
}

func TestOrganizationImagesMustBeImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	script := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`)

	client.ActingAs(&user).
		Upload("/settings/llc", url.Values{"_method": {"PATCH"}, "name": {"Example LLC"}},
			webtest.File{Field: "logo", Name: "logo.svg", Content: script},
			webtest.File{Field: "signature", Name: "signature.png", Content: script},
			webtest.File{Field: "stamp", Name: "stamp.svg", Content: script},
		).
		AssertInvalid("logo", "signature", "stamp")
	client.AssertDatabaseCount("organizations", 0)
}

func TestOnlyOwnersSeeTheirOrganizationFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user, stranger := client.Create(factories.User), client.Create(factories.User)

	saveImages(t, client, &user, "/settings/llc", nil, "signature")
	organization := onlyOrganization(t, client)
	signature := "/" + *organization.SignaturePath

	client.ActingAs(&user).Get(signature).AssertOK().AssertHeader("Content-Type", "image/png")
	client.ActingAs(&stranger).Get(signature).AssertNotFound()
	client.NewBrowser().Get(signature).AssertRedirect("/login")

	saveImages(t, client, &stranger, "/settings/llc", nil, "logo")
	theirs, err := model.Query[models.Organization]().WhereEq("user_id", stranger.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&stranger).
		Get(fmt.Sprintf("/%s/..%%2F%d%%2F%s", theirs.Directory(), organization.ID, path.Base(signature))).
		AssertNotFound()
}

func TestGuestsCannotReachOrganizations(t *testing.T) {
	client := tests.New(t)

	client.Get("/settings/self-employed").AssertRedirect("/login")
	client.Get("/settings/llc").AssertRedirect("/login")
	client.PatchJSON("/settings/llc", db.Values{"name": "Example LLC"}).AssertUnauthorized()
	client.AssertDatabaseCount("organizations", 0)
}

func saveImages(t *testing.T, client *laraveltest.Client, user *models.User, path string, fields url.Values, images ...string) {
	t.Helper()

	form := url.Values{"_method": {"PATCH"}, "name": {"Example"}}
	maps.Copy(form, fields)

	files := make([]webtest.File, len(images))
	for i, image := range images {
		files[i] = webtest.FakeImage(image, image+".png", 8, 8)
	}

	client.ActingAs(user).Upload(path, form, files...).AssertValid().AssertRedirect(path)
}

func onlyOrganization(t *testing.T, client *laraveltest.Client) models.Organization {
	t.Helper()

	organization, err := model.Query[models.Organization]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return organization
}
