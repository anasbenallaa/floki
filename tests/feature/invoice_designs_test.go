package feature_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var invoiceLayout = map[string]any{
	"settings": map[string]any{"paper": "a4", "margin": 48},
	"header": []any{
		map[string]any{"id": "a", "type": "logo", "hidden": true, "settings": map[string]any{"height": 64}},
	},
	"body": []any{
		map[string]any{"id": "b", "type": "text", "hidden": false, "settings": map[string]any{
			"text": "{{company.name}}\nICE {{company.ice}}", "heading": "", "uppercase": false,
		}},
	},
	"footer": []any{
		map[string]any{"id": "c", "type": "stamp", "hidden": false, "settings": map[string]any{"height": 96}},
	},
}

func TestInvoiceDesignsNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/settings/invoices").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/settings/invoices").AssertRedirect("/email/verify")
}

func TestInvoiceDesignsShowTheDetailsOfTheirOrganization(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) {
		o.Name = new("Example LLC")
		o.OwnerCountry = new("MA")
		o.LogoPath = new("organizations/1/logo.png")
		o.StampPath = new("organizations/1/stamp.png")
	})
	client.Create(factories.InvoiceDesign.For(&organization, "organization"), func(d *models.InvoiceDesign) { d.Name = "Classic" })
	client.Create(factories.InvoiceDesign.For(factories.Organization.For(factories.User, "user"), "organization"))

	client.ActingAs(&user).Get("/settings/invoices").
		AssertInertia("settings/InvoiceDesigns").
		AssertProp("organizations.0.type", "self-employed").
		AssertProp("organizations.0.designs", []any{}).
		AssertProp("organizations.0.details.2", map[string]any{"key": "ice", "label": "ICE", "value": ""}).
		AssertProp("organizations.1.label", "LLC").
		AssertProp("organizations.1.logo_path", "organizations/1/logo.png").
		AssertProp("organizations.1.stamp_path", "organizations/1/stamp.png").
		AssertProp("organizations.1.details.0", map[string]any{"key": "name", "label": "Legal name", "value": "Example LLC"}).
		AssertProp("organizations.1.details.12.value", "Morocco").
		AssertProp("organizations.1.designs.0.name", "Classic").
		AssertPropMissing("organizations.1.designs.1")
	client.ActingAs(&user).Get("/settings/invoices/create?organization=llc").
		AssertInertia("settings/NewInvoiceDesign").
		AssertProp("organizations.1.details.0.value", "Example LLC")
}

func TestUsersCanCreateAndUpdateInvoiceDesigns(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	design := client.Create(factories.InvoiceDesign.For(factories.Organization.For(&user, "user"), "organization"))
	browser := client.ActingAs(&user)

	for _, name := range []string{"Classic", "Modern"} {
		browser.PostJSON("/settings/invoices", map[string]any{
			"organization": "self-employed", "name": name, "layout": invoiceLayout,
		}).AssertInertia("invoices/Editor").
			AssertProp("design.name", name).
			AssertProp("design.is_default", name == "Classic").
			AssertProp("design.layout.settings.margin", 48).
			AssertProp("design.layout.header.0.hidden", true).
			AssertProp("design.layout.body.0.settings.text", "{{company.name}}\nICE {{company.ice}}").
			AssertProp("design.layout.footer.0.type", "stamp")
	}

	path := fmt.Sprintf("/settings/invoices/%d", design.ID)

	browser.PatchJSON(path, map[string]any{"name": "Simple"}).
		AssertProp("design.name", "Simple").
		AssertProp("design.layout.body.0.type", "items")
	browser.PatchJSON(path, map[string]any{"layout": invoiceLayout}).
		AssertProp("design.name", "Simple").
		AssertProp("design.layout.body.0.type", "text")
}

func TestInvoiceDesignsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	block := func(values map[string]any) map[string]any {
		return map[string]any{"header": []any{}, "body": []any{values}, "footer": []any{}}
	}

	for field, input := range map[string]map[string]any{
		"organization":                {"organization": "bank", "name": "A", "layout": invoiceLayout},
		"name":                        {"organization": "llc", "name": " ", "layout": invoiceLayout},
		"layout.body.0.type":          {"organization": "llc", "name": "A", "layout": block(map[string]any{"id": "a", "type": "script"})},
		"layout.body.0.id":            {"organization": "llc", "name": "A", "layout": block(map[string]any{"type": "text"})},
		"layout.body.0.settings.text": {"organization": "llc", "name": "A", "layout": block(map[string]any{"id": "a", "type": "text", "settings": map[string]any{"text": strings.Repeat("a", 5001)}})},
		"layout.body.0.settings.list": {"organization": "llc", "name": "A", "layout": block(map[string]any{"id": "a", "type": "text", "settings": map[string]any{"list": []any{1}}})},
	} {
		client.ActingAs(&user).PostJSON("/settings/invoices", input).AssertInvalid(field)
	}
	client.AssertDatabaseCount("invoice_designs", 0)
}

func TestAnOrganizationHasOneDefaultInvoiceDesign(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	llc := client.Create(factories.Organization.For(&user, "user"))
	selfEmployed := client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) { o.Type = models.SelfEmployed })
	isDefault := func(d *models.InvoiceDesign) { d.IsDefault = true }
	first := client.Create(factories.InvoiceDesign.For(&llc, "organization"), isDefault)
	second := client.Create(factories.InvoiceDesign.For(&llc, "organization"))
	other := client.Create(factories.InvoiceDesign.For(&selfEmployed, "organization"), isDefault)
	browser := client.ActingAs(&user)
	assertDefault := func(design models.InvoiceDesign, isDefault bool) {
		t.Helper()
		client.AssertDatabaseHas("invoice_designs", db.Values{"id": design.ID, "is_default": isDefault})
	}

	browser.Post(fmt.Sprintf("/settings/invoices/%d/default", second.ID), nil).AssertProp("design.is_default", true)
	assertDefault(first, false)
	assertDefault(second, true)
	assertDefault(other, true)

	browser.Delete(fmt.Sprintf("/settings/invoices/%d", second.ID)).AssertInertia("settings/InvoiceDesigns")
	assertDefault(first, true)
	assertDefault(other, true)

	browser.Delete(fmt.Sprintf("/settings/invoices/%d", first.ID))
	client.AssertDatabaseCount("invoice_designs", 1)
}

func TestUsersCannotReachTheInvoiceDesignsOfOthers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.InvoiceDesign.For(factories.Organization.For(factories.User, "user"), "organization"))
	path := fmt.Sprintf("/settings/invoices/%d", theirs.ID)
	browser := client.ActingAs(&user)

	browser.Get(path).AssertNotFound()
	browser.PatchJSON(path, map[string]any{"name": "Mine"}).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	browser.Post(path+"/default", nil).AssertNotFound()
	browser.Upload(path+"/images", nil, webtest.FakeImage("image", "paper.png", 8, 8)).AssertNotFound()
	client.AssertDatabaseHas("invoice_designs", db.Values{"id": theirs.ID, "name": theirs.Name, "is_default": false})
}

func TestInvoiceDesignsCanHaveAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	disk := client.Disk("local")
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	organization := client.Create(factories.Organization.For(&user, "user"))
	browser := client.ActingAs(&user)

	// The second design is a copy of the first one, with the same image...
	var paths []string
	for range 2 {
		design := client.Create(factories.InvoiceDesign.For(&organization, "organization"))
		paths = append(paths, fmt.Sprintf("/settings/invoices/%d", design.ID))
	}
	image, replaced := uploadInvoiceImage(t, browser, paths[0]), uploadInvoiceImage(t, browser, paths[0])
	for _, path := range paths {
		browser.PatchJSON(path, map[string]any{"layout": map[string]any{"settings": map[string]any{"image": image}}}).
			AssertProp("design.layout.settings.image", image)
	}
	disk.AssertExists(image).AssertExists(replaced)

	browser.Get("/"+image).AssertOK().AssertHeader("Content-Type", "image/png")
	client.ActingAs(&stranger).Get("/" + image).AssertNotFound()

	client.ActingAs(&user).Delete(paths[0]).AssertRedirect("/settings/invoices")
	disk.AssertExists(image).AssertMissing(replaced)
	client.ActingAs(&user).Delete(paths[1]).AssertRedirect("/settings/invoices")
	disk.AssertMissing(image)
}

func TestInvoiceImagesAreChecked(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	design := client.Create(factories.InvoiceDesign.For(factories.Organization.For(&user, "user"), "organization"))
	path := fmt.Sprintf("/settings/invoices/%d/images", design.ID)
	script := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`)

	client.ActingAs(&user).Upload(path, nil).AssertInvalid("image")
	client.ActingAs(&user).Upload(path, nil, webtest.File{Field: "image", Name: "paper.png", Content: script}).AssertInvalid("image")
}

func uploadInvoiceImage(t *testing.T, browser *laraveltest.Client, design string) string {
	t.Helper()

	response := browser.Upload(design+"/images", nil, webtest.FakeImage("image", "paper.png", 8, 8)).AssertCreated()

	var image struct{ Path string }
	if err := json.Unmarshal([]byte(response.Body), &image); err != nil {
		t.Fatal(err)
	}

	return image.Path
}

func TestADesignKeepsTheSizeOfTheClientDetailsInEuros(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	design := client.Create(factories.InvoiceDesign.For(factories.Organization.For(&user, "user"), "organization"))
	browser := client.ActingAs(&user)

	layout := map[string]any{"settings": map[string]any{"detailsSize": 14}, "header": []any{}, "body": []any{}, "footer": []any{}}
	path := fmt.Sprintf("/settings/invoices/%d", design.ID)

	browser.PatchJSON(path, map[string]any{"layout": layout}).AssertProp("design.layout.settings.detailsSize", 14)
	browser.Get(path).AssertProp("design.layout.settings.detailsSize", 14)
}
