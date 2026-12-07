package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/search"
	"app/tests"
)

// find returns what a search shows, like "LLC: EIN, 12-3456789".
func find(browser *laraveltest.Client, text string) []string {
	found := []string{}
	for _, group := range browser.GetJSON("/search?q=" + url.QueryEscape(text)).AssertOK().JSON[[]search.Group]() {
		for _, entry := range group.Entries {
			found = append(found, group.Heading+": "+entry.Label+", "+entry.Detail)
		}
	}

	return found
}

func assertFinds(t *testing.T, browser *laraveltest.Client, text string, want ...string) {
	t.Helper()

	if found := find(browser, text); !slices.Equal(found, want) {
		t.Errorf("searching %q found %q, want %q", text, found, want)
	}
}

func TestSearchNeedsAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/search").AssertUnauthorized()

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).GetJSON("/search").AssertForbidden()
}

func TestSearchFindsTheDetailsOfOrganizations(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Organization.For("user", &user), func(o *models.Organization) {
		o.Type = models.SelfEmployed
		o.Name = new("Atlas Studio")
		o.Address = new("12 Rue des Orangers")
	})
	client.Create(factories.Organization.For("user", &user), func(o *models.Organization) {
		o.Name = new("Example LLC")
		o.EIN = new("12-3456789")
		o.Address = new("1 Main St, Ste R")
		o.OwnerAddress = new("34 Avenue Hassan II")
	})
	client.Create(factories.Organization.For("user", factories.User), func(o *models.Organization) {
		o.Address = new("5 Other St")
	})
	browser := client.ActingAs(&user)

	// By their label...
	assertFinds(t, browser, "address",
		"Self-employed: Address, 12 Rue des Orangers",
		"LLC: Mailing address, 1 Main St, Ste R",
		"LLC: Owner address, 34 Avenue Hassan II")

	// By their value...
	assertFinds(t, browser, "orangers", "Self-employed: Address, 12 Rue des Orangers")

	// And by words of both, with the organization they belong to...
	assertFinds(t, browser, " MAIN llc  address ", "LLC: Mailing address, 1 Main St, Ste R")
	assertFinds(t, browser, "ein llc", "LLC: EIN, 12-3456789")
	assertFinds(t, browser, "orangers llc")

	browser.GetJSON("/search?q=orangers").AssertJSONPath("0.entries.0.url", "/settings/self-employed")
	browser.GetJSON("/search?q=ein").AssertJSONPath("1.entries.0.url", "/settings/llc")
}

func TestSearchFindsDocuments(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	document := client.Create(factories.Document.For("organization", &organization), func(d *models.Document) {
		d.Type = models.Form5472
		d.Title = "Tax return"
		d.Year = new(2025)
	})
	client.Create(factories.Document.For("organization", factories.Organization.For("user", factories.User)),
		func(d *models.Document) { d.Title = "Their tax return" })
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "tax return", "Documents: Tax return, Filed Form 5472 / 1120")
	assertFinds(t, browser, "5472 2025", "Documents: Tax return, Filed Form 5472 / 1120")

	browser.GetJSON("/search?q=tax").
		AssertJSONPath("2.entries.0.url", fmt.Sprintf("/settings/llc/documents/%d", document.ID)).
		AssertJSONPath("2.entries.0.isFile", true)

	selfEmployed := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	attestation := client.Create(factories.Document.For("organization", &selfEmployed), func(d *models.Document) {
		d.Type, d.Title = models.AEAttestation, "AE 2026"
	})
	browser.GetJSON("/search?q=AE+2026").
		AssertJSONPath("2.entries.0.url", fmt.Sprintf("/settings/self-employed/documents/%d", attestation.ID)).
		AssertJSONPath("2.entries.0.detail", "Attestation auto-entrepreneur (AE)")
}

func TestSearchFindsLoginsWithoutTheirSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	login := client.Create(factories.Login.For("user", &user), func(l *models.Login) {
		l.Websites = db.JSON[[]string]{V: []string{"github.com", "gist.github.com"}}
		l.Username = new("sam")
		l.Password = crypt.NewEncrypted("correct-horse")
		l.Notes = new(crypt.NewEncrypted("battery-staple"))
	})
	client.Create(factories.Login.For("user", factories.User), func(l *models.Login) {
		l.Websites = db.JSON[[]string]{V: []string{"github.com"}}
	})
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "gist", "Vault: github.com, gist.github.com, sam")
	assertFinds(t, browser, "sam github", "Vault: github.com, gist.github.com, sam")
	assertFinds(t, browser, "horse")
	assertFinds(t, browser, "staple")

	browser.GetJSON("/search?q=github").
		AssertJSONPath("12.entries.0.url", fmt.Sprintf("/vault/logins/%d", login.ID)).
		AssertDontSee("horse").
		AssertDontSee("staple")
}

func TestSearchFindsStorageKeysWithoutTheirSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := client.Create(factories.StorageKey.For("user", &user), func(k *models.StorageKey) {
		k.Name = "Backups"
		k.Endpoint = new("https://account.r2.cloudflarestorage.com")
		k.Bucket = new("floki-backups")
		k.AccessKeyID = crypt.NewEncrypted("key-id")
		k.SecretAccessKey = crypt.NewEncrypted("correct-horse")
		k.Notes = new(crypt.NewEncrypted("battery-staple"))
	})
	client.Create(factories.StorageKey.For("user", factories.User), func(k *models.StorageKey) {
		k.Name = "Backups"
	})
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "backups", "Vault: Backups, floki-backups")
	assertFinds(t, browser, "r2 access key", "Vault: Backups, floki-backups")
	assertFinds(t, browser, "key-id")
	assertFinds(t, browser, "horse")
	assertFinds(t, browser, "staple")

	browser.GetJSON("/search?q=backups").
		AssertJSONPath("12.entries.0.url", fmt.Sprintf("/vault/storage-keys/%d", key.ID)).
		AssertDontSee("key-id").
		AssertDontSee("horse").
		AssertDontSee("staple")
}

func TestSearchFindsEmailAccountsWithoutTheirSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.EmailAccount.For("user", &user), func(a *models.EmailAccount) {
		a.Name = "Acme mail"
		a.Host = new("smtp.example.com")
		a.Username = new(crypt.NewEncrypted("hello@example.com"))
		a.Password = new(crypt.NewEncrypted("correct-horse"))
	})
	client.Create(factories.EmailAccount.For("user", factories.User), func(a *models.EmailAccount) {
		a.Name = "Acme mail"
	})
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "acme", "Vault: Acme mail, SMTP · smtp.example.com")
	assertFinds(t, browser, "email smtp", "Vault: Acme mail, SMTP · smtp.example.com")
	assertFinds(t, browser, "hello@example.com")
	assertFinds(t, browser, "horse")

	browser.GetJSON("/search?q=acme").
		AssertJSONPath("12.entries.0.url", fmt.Sprintf("/vault/email-accounts/%d", account.ID)).
		AssertDontSee("hello@example.com").
		AssertDontSee("horse")
}

func TestSearchFindsCloudflareTokensWithoutTheirSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := client.Create(factories.CloudflareToken.For("user", &user), func(c *models.CloudflareToken) {
		c.Name = "Nexudev"
		c.Tag = new("Clients")
		c.Token = crypt.NewEncrypted("correct-horse")
		c.Notes = new(crypt.NewEncrypted("battery-staple"))
	})
	client.Create(factories.CloudflareToken.For("user", factories.User), func(c *models.CloudflareToken) {
		c.Name = "Nexudev"
	})
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "nexudev", "Vault: Nexudev, Cloudflare token")
	assertFinds(t, browser, "cloudflare r2", "Vault: Nexudev, Cloudflare token")
	assertFinds(t, browser, "clients", "Vault: Nexudev, Cloudflare token")
	assertFinds(t, browser, "horse")
	assertFinds(t, browser, "staple")

	browser.GetJSON("/search?q=nexudev").
		AssertJSONPath("12.entries.0.url", fmt.Sprintf("/vault/cloudflare-tokens/%d", token.ID)).
		AssertDontSee("horse").
		AssertDontSee("staple")
}

func TestSearchFindsMonitors(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	kuma := httpclienttest.New(client).Respond("*", httpclienttest.Text(`# TYPE monitor_status gauge
monitor_status{monitor_id="1",monitor_name="DB Local",monitor_type="port",monitor_url="null",monitor_hostname="10.0.0.1",monitor_port="5432"} 1
monitor_status{monitor_id="2",monitor_name="Orders",monitor_type="mysql",monitor_url="null",monitor_hostname="null",monitor_port="null"} 1
monitor_status{AcmeStaging="",monitor_id="3",monitor_name="Shop",monitor_type="http",monitor_url="https://shop.example.com",monitor_hostname="null",monitor_port="null"} 0
`))
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "DB", "Uptime: DB Local, 10.0.0.1:5432", "Uptime: Orders, ")
	assertFinds(t, browser, "mysql", "Uptime: Orders, ")
	assertFinds(t, browser, "shop.example", "Uptime: Shop, shop.example.com")
	assertFinds(t, browser, "acme staging", "Uptime: Shop, shop.example.com")

	browser.GetJSON("/search?q=shop").AssertJSONPath("13.entries.0.url", "/uptime/http/3")
	kuma.AssertSentCount(1)
}

func TestSearchWorksWithoutUptimeKuma(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).Respond("*", httpclienttest.Status(500))
	user := client.Create(factories.User)
	client.Create(factories.Organization.For("user", &user), func(o *models.Organization) { o.EIN = new("12-3456789") })

	assertFinds(t, client.ActingAs(&user), "ein", "LLC: EIN, 12-3456789")
}

func TestSearchFindsInvoiceDesigns(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.InvoiceDesign.For("organization", factories.Organization.For("user", &user)),
		func(d *models.InvoiceDesign) { d.Name = "Classic" })
	client.Create(factories.InvoiceDesign.For("organization", factories.Organization.For("user", factories.User)),
		func(d *models.InvoiceDesign) { d.Name = "Classic" })

	assertFinds(t, client.ActingAs(&user), "classic", "Invoice designs: Classic, LLC")
}
