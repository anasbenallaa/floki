package feature_test

import (
	"fmt"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnInvoiceToACompanyInFranceHasEverythingThatItsPaperSays(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	v2m := client.Create(factories.Client.For(&user, "user"), func(c *models.Client) {
		c.Name, c.Country = "V2M COURTAGE", "FR"
		c.Address, c.City, c.ZipCode = new("12 rue Nationale"), new("VILLEFRANCHE-SUR-SAONE"), new("69400")
		c.Identifiers.V = map[string]string{"vat_number": "FR47947790051", "registration_number": "94779005100033"}
	})
	atlas := client.Create(factories.Client.For(&user, "user"), func(c *models.Client) {
		c.Name = "Atlas"
		c.Identifiers.V = map[string]string{"ice": "001234567000089"}
	})
	client.TravelTo(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	paid := func(number string, c models.Client, currency *string) models.Invoice {
		income := createIncome(client, &organization, "2026-12-15", 6000)

		return client.Create(factories.Invoice.For(&organization, "organization").For(&income, "income"),
			func(i *models.Invoice) {
				i.Number, i.ClientID, i.Currency = number, &c.ID, currency
			})
	}
	euros := paid("2026047", v2m, new("EUR"))
	dirhams := paid("2026046", atlas, nil)

	browser.Get(fmt.Sprintf("/invoices/%d", euros.ID)).
		AssertProp("invoice.currency", "EUR").
		AssertProp("invoice.customer.name", "V2M COURTAGE").
		AssertProp("invoice.customer.identifier", "SIREN 947790051").
		AssertProp("invoice.customer.vat_number", "FR47947790051").
		AssertProp("invoice.customer.siret", "94779005100033").
		AssertProp("invoice.customer.address", "12 rue Nationale\n69400 VILLEFRANCHE-SUR-SAONE").
		AssertProp("invoice.customer.country", "FR")
	browser.Get("/invoices").
		AssertProp("invoices.0.customer.vat_number", "").
		AssertProp("invoices.0.currency", nil)

	// An invoice in dirhams is as it was...
	browser.Get(fmt.Sprintf("/invoices/%d", dirhams.ID)).
		AssertProp("invoice.currency", nil).
		AssertProp("invoice.customer.identifier", "ICE 001234567000089").
		AssertProp("invoice.customer.vat_number", "").
		AssertProp("invoice.customer.siret", "")
}
