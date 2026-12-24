package feature_test

import (
	"fmt"
	"maps"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestClientsNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/clients").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/clients").AssertRedirect("/email/verify")
}

func TestUsersCanAddClientsFromDifferentCountries(t *testing.T) {
	cases := map[string]struct {
		kind, country string
		identifiers   map[string]string
		want          map[string]string
	}{
		"a person in Morocco": {
			"individual", "MA",
			map[string]string{"cin": "ab 123456", "rib": "022 780 0000012345678901 34"},
			map[string]string{"cin": "AB123456", "rib": "022780000001234567890134"},
		},
		"a company in Morocco": {
			"company", "MA",
			map[string]string{"ice": "001234567000089", "fiscal_id": "12345678", "cnss": "1234567", "patente": "", "cin": "AB123456"},
			map[string]string{"ice": "001234567000089", "fiscal_id": "12345678", "cnss": "1234567"},
		},
		"a company in the United States": {
			"company", "US",
			map[string]string{"ein": "12-3456789"},
			map[string]string{"ein": "12-3456789"},
		},
		"a company in Europe": {
			"company", "DE",
			map[string]string{"vat_number": "de 123456789", "registration_number": "HRB 123 456"},
			map[string]string{"vat_number": "DE123456789", "registration_number": "HRB 123 456"},
		},
		"a company in France": {
			"company", "FR",
			map[string]string{"vat_number": "fr 47 947790051", "registration_number": "947 790 051 00033"},
			map[string]string{"vat_number": "FR47947790051", "registration_number": "94779005100033"},
		},
		"a company elsewhere": {
			"company", "CA",
			map[string]string{"tax_id": "123456789 RT0001"},
			map[string]string{"tax_id": "123456789 RT0001"},
		},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			client.ActingAs(&user).
				PostJSON("/clients", db.Values{
					"type": test.kind, "status": "active", "name": "Atlas Studio", "country": test.country, "identifiers": test.identifiers,
				}).
				AssertRedirect("/clients").
				AssertFlash("toast", "Client saved")

			saved, err := model.Query[models.Client]().First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if saved.UserID != user.ID || string(saved.Type) != test.kind || saved.Country != test.country {
				t.Errorf("the client wasn't saved as it was entered: %+v", saved)
			}
			if !maps.Equal(saved.Identifiers.V, test.want) {
				t.Errorf("the identifiers are %v, want %v", saved.Identifiers.V, test.want)
			}
		})
	}
}

func TestClientsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.
		PostJSON("/clients", db.Values{"type": "friend", "status": "great", "name": "", "country": "Morocco", "email": "atlas"}).
		AssertInvalid("type", "status", "name", "country", "email")
	browser.
		PostJSON("/clients", db.Values{
			"type": "company", "name": "Atlas Studio", "country": "MA",
			"identifiers": map[string]string{"ice": "123", "fiscal_id": "12A", "rib": "1"},
		}).
		AssertInvalid("identifiers.ice", "identifiers.fiscal_id", "identifiers.rib")
	browser.
		PostJSON("/clients", db.Values{
			"type": "company", "name": "Example Inc", "country": "US", "state": "New York", "zip_code": "1000",
			"identifiers": map[string]string{"ein": "123456789"},
		}).
		AssertInvalid("identifiers.ein", "state", "zip_code")
	client.AssertDatabaseCount("clients", 0)
}

func TestUsersSeeTheirClients(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for _, name := range []string{"Zellige", "atlas Studio"} {
		client.Create(factories.Client.For(&user, "user"), func(c *models.Client) { c.Name = name })
	}
	client.Create(factories.Client.For(factories.User, "user"))
	browser := client.ActingAs(&user)

	browser.Get("/clients").AssertOK().
		AssertInertia("clients/Index").
		AssertPropMissing("clients.2").
		AssertProp("clients.0.name", "atlas Studio").
		AssertProp("clients.1.name", "Zellige")
	browser.Get("/clients/create").AssertOK().
		AssertInertia("clients/Create").
		AssertProp("regions.0.company.0.label", "ICE")
}

func TestUsersCanChangeAndDeleteAClient(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	saved := client.Create(factories.Client.For(&user, "user"), func(c *models.Client) {
		c.Identifiers.V["ice"] = "001234567000089"
	})
	path := client.Route("clients.edit", "client", saved.ID)
	browser := client.ActingAs(&user)

	browser.Get(path).AssertOK().
		AssertInertia("clients/Edit").
		AssertProp("client.identifiers.ice", "001234567000089")

	browser.
		PatchJSON(path, db.Values{
			"type": "individual", "status": "flagged", "name": "Sam Doe", "country": "US", "email": "sam@example.com",
			"phone": "+1 555 0100", "address": "1 Main St", "city": "New York", "state": "NY", "zip_code": "10001",
			"identifiers": map[string]string{"ice": "001234567000089"},
		}).
		AssertRedirect(path).
		AssertFlash("toast", "Client saved")
	client.AssertDatabaseHas("clients", db.Values{
		"id": saved.ID, "type": "individual", "status": "flagged", "name": "Sam Doe", "country": "US", "email": "sam@example.com",
		"phone": "+1 555 0100", "address": "1 Main St", "city": "New York", "state": "NY", "zip_code": "10001",
	})
	browser.Get(path).AssertProp("client.identifiers", map[string]any{})

	// Only America has states...
	browser.
		PatchJSON(path, db.Values{"type": "individual", "status": "active", "name": "Sam Doe", "country": "FR", "state": "NY"}).
		AssertRedirect(path)
	client.AssertDatabaseHas("clients", db.Values{"id": saved.ID, "country": "FR", "state": nil})

	browser.Delete(path).AssertRedirect("/clients").AssertFlash("toast", "Client deleted")
	client.AssertModelMissing(&saved)
}

func TestSeveralClientsCanGetAStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	saved := client.CreateMany(3, factories.Client.For(&user, "user"))
	theirs := client.Create(factories.Client.For(factories.User, "user"))
	browser := client.ActingAs(&user)

	browser.
		PatchJSON("/clients/statuses", map[string]any{
			"clients": []int64{saved[0].ID, saved[1].ID, theirs.ID}, "status": "archived",
		}).
		AssertRedirect("/clients").
		AssertFlash("toast", "Clients saved")

	for id, status := range map[int64]string{
		saved[0].ID: "archived", saved[1].ID: "archived", saved[2].ID: "active", theirs.ID: "active",
	} {
		client.AssertDatabaseHas("clients", db.Values{"id": id, "status": status})
	}

	browser.PatchJSON("/clients/statuses", map[string]any{"clients": []int64{}, "status": "gone"}).
		AssertInvalid("clients", "status")
}

func TestUsersCannotReachTheClientsOfOthers(t *testing.T) {
	client := tests.New(t)
	stranger := client.Create(factories.User)
	saved := client.Create(factories.Client.For(factories.User, "user"))
	path := client.Route("clients.edit", "client", saved.ID)
	browser := client.ActingAs(&stranger)

	browser.Get(path).AssertNotFound()
	browser.PatchJSON(path, db.Values{"type": "company", "name": "Stolen", "country": "MA"}).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&saved)
}

func TestSearchFindsClients(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	saved := client.Create(factories.Client.For(&user, "user"), func(c *models.Client) {
		c.Name = "Atlas Studio"
		c.City = new("Rabat")
		c.Identifiers.V["ice"] = "001234567000089"
	})
	client.Create(factories.Client.For(&user, "user"), func(c *models.Client) {
		c.Name = "Zellige"
		c.Status = models.FlaggedClient
	})
	client.Create(factories.Client.For(factories.User, "user"), func(c *models.Client) { c.Name = "Atlas Shop" })
	browser := client.ActingAs(&user)

	for _, text := range []string{"atlas", "rabat company", "ice 0012345"} {
		assertFinds(t, browser, text, "Clients: Atlas Studio, Company, Morocco")
	}
	assertFinds(t, browser, "atlas paris")
	assertFinds(t, browser, "red flag", "Clients: Zellige, Company, Morocco, Red flag")

	browser.GetJSON("/search?q=atlas").AssertJSONPath("5.entries.0.url", fmt.Sprintf("/clients/%d", saved.ID))
}
