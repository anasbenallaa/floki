package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const exchangeRates = `<?xml version="1.0" encoding="UTF-8"?>
<gesmes:Envelope xmlns:gesmes="http://www.gesmes.org/xml/2002-08-01" xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref">
	<gesmes:subject>Reference rates</gesmes:subject>
	<Cube>
		<Cube time='2026-12-04'>
			<Cube currency='USD' rate='1.25'/>
			<Cube currency='GBP' rate='0.5'/>
		</Cube>
	</Cube>
</gesmes:Envelope>`

func accountInput(values map[string]any) map[string]any {
	account := map[string]any{
		"name": "Main account", "type": "bank", "provider": "", "currency": "USD",
		"opening_balance": 150050, "opened_on": "", "statement_balance": nil, "statement_on": "", "is_active": true,
	}
	for key, value := range values {
		account[key] = value
	}

	return account
}

func TestAccountsNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/settings/llc/accounts", accountInput(nil)).AssertUnauthorized()

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).PostJSON("/settings/llc/accounts", accountInput(nil)).AssertForbidden()
	client.AssertDatabaseCount("accounts", 0)
}

func TestUsersCanAddChangeAndDeleteAccounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/settings/llc/accounts", accountInput(nil)).AssertRedirect("/settings/llc")
	browser.PostJSON("/settings/llc/accounts", accountInput(map[string]any{
		"name": "Card payments", "type": "processor", "provider": "stripe",
		"opening_balance": -2500, "opened_on": "2026-01-01", "statement_balance": 0, "statement_on": "2026-11-30",
	})).AssertRedirect("/settings/llc")

	browser.Get("/settings/llc").
		AssertProp("accounts.0.name", "Card payments").
		AssertProp("accounts.0.type", "processor").
		AssertProp("accounts.0.provider", "stripe").
		AssertProp("accounts.0.opening_balance", -2500).
		AssertProp("accounts.0.opened_on", "2026-01-01").
		AssertProp("accounts.0.statement_balance", 0).
		AssertProp("accounts.0.statement_on", "2026-11-30").
		AssertProp("accounts.1.name", "Main account").
		AssertProp("accounts.1.provider", nil).
		AssertProp("accounts.1.opened_on", nil).
		AssertProp("accounts.1.statement_balance", nil).
		AssertProp("accounts.1.is_active", true)
	browser.Get("/settings/self-employed").AssertPropMissing("accounts")

	account, err := model.Query[models.Account]().WhereEq("name", "Card payments").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/settings/llc/accounts/%d", account.ID)
	browser.PatchJSON(path, accountInput(map[string]any{"name": "Old card payments", "is_active": false})).
		AssertRedirect("/settings/llc")
	client.AssertDatabaseHas("accounts", db.Values{
		"id": account.ID, "name": "Old card payments", "provider": nil, "statement_balance": nil, "is_active": false,
	})

	// Those that aren't used anymore come last...
	browser.Get("/settings/llc").AssertProp("accounts.1.name", "Old card payments")

	browser.Delete(path).AssertRedirect("/settings/llc")
	client.AssertModelMissing(&account)
}

func TestAccountsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for field, values := range map[string]map[string]any{
		"name":              {"name": " "},
		"type":              {"type": "wallet"},
		"provider":          {"provider": "piggy-bank"},
		"currency":          {"currency": "XXX"},
		"opening_balance":   {"opening_balance": "a lot"},
		"opened_on":         {"opened_on": "soon"},
		"statement_balance": {"statement_on": "2026-11-30"},
		"statement_on":      {"statement_balance": 100},
	} {
		client.ActingAs(&user).
			PostJSON("/settings/llc/accounts", accountInput(values)).
			AssertInvalid(field)
	}

	client.ActingAs(&user).
		PostJSON("/settings/llc/accounts", accountInput(map[string]any{
			"opened_on": "2026-03-10", "statement_balance": 100, "statement_on": "2026-03-09",
		})).
		AssertInvalid("statement_on")
	client.AssertDatabaseCount("accounts", 0)
}

func TestUsersCantReachTheAccountsOfOthers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.Account.For("organization", factories.Organization.For("user", factories.User)))
	path := fmt.Sprintf("/settings/llc/accounts/%d", account.ID)

	client.ActingAs(&user).PatchJSON(path, accountInput(nil)).AssertNotFound()
	client.ActingAs(&user).Delete(path).AssertNotFound()
	client.AssertModelExists(&account)
}

func TestOtherCurrenciesComeWithTheirRates(t *testing.T) {
	client := tests.New(t)
	bank := httpclienttest.New(client).Respond("*", httpclienttest.Text(exchangeRates))
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	client.Create(factories.Account.For("organization", &organization))
	browser := client.ActingAs(&user)

	browser.Get("/settings/llc").LoadDeferredProps().AssertPropMissing("rates")
	bank.AssertNothingSent()

	client.Create(factories.Account.For("organization", &organization), func(a *models.Account) { a.Currency = "EUR" })

	for range 2 {
		browser.Get("/settings/llc").
			AssertPropMissing("rates").
			LoadDeferredProps().
			AssertProp("rates", map[string]any{"USD": 1, "EUR": 1.25, "GBP": 2.5})
	}
	bank.AssertSentCount(1)
}

func TestThePageWorksWithoutTheRates(t *testing.T) {
	client := tests.New(t)
	answer := httpclienttest.Status(503)
	httpclienttest.New(client).Respond("*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		return answer
	}))
	user := client.Create(factories.User)
	client.Create(factories.Account.For("organization", factories.Organization.For("user", &user)),
		func(a *models.Account) { a.Currency = "EUR" })

	client.ActingAs(&user).Get("/settings/llc").LoadDeferredProps().AssertOK().AssertPropMissing("rates.EUR")

	// It's tried again with the next visit...
	answer = httpclienttest.Text(exchangeRates)
	client.ActingAs(&user).Get("/settings/llc").LoadDeferredProps().AssertProp("rates.EUR", 1.25)
}

func TestSearchFindsAccounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Account.For("organization", factories.Organization.For("user", &user)),
		func(a *models.Account) { a.Name, a.Provider, a.Currency = "Savings", new(models.Wise), "EUR" })
	client.Create(factories.Account.For("organization", factories.Organization.For("user", factories.User)),
		func(a *models.Account) { a.Name = "Savings" })
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "savings", "Banks and payment processors: Savings, Bank, EUR")
	assertFinds(t, browser, "wise eur", "Banks and payment processors: Savings, Bank, EUR")

	browser.GetJSON("/search?q=savings").AssertJSONPath("3.entries.0.url", "/settings/llc")
}
