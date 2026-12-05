package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const transactionsPath = "/income/llc/transactions"

func transactionInput(values map[string]any) map[string]any {
	transaction := map[string]any{
		"type": "in", "date": "2026-03-10", "account_id": nil, "currency": nil, "amount": 120000, "fee": 0,
		"to_account_id": nil, "to_amount": nil, "usd_rate": nil, "mad_rate": 10, "category": "client_revenue",
		"client_id": nil, "counterparty": "Acme", "description": "Website", "note": nil, "is_draft": false,
	}
	for key, value := range values {
		transaction[key] = value
	}

	return transaction
}

func createAccount(client *laraveltest.Client, organization *models.Organization, name, currency string) models.Account {
	return client.Create(factories.Account.For("organization", organization), func(a *models.Account) {
		a.Name = name
		a.Currency = currency
		a.OpeningBalance = 0
	})
}

// createTransaction is money that a client paid into an account, unless a change says otherwise.
func createTransaction(client *laraveltest.Client, account *models.Account, day string, changes ...func(*models.Transaction)) models.Transaction {
	return client.Create(factories.Transaction, func(t *models.Transaction) {
		t.OrganizationID = account.OrganizationID
		t.AccountID = &account.ID
		t.Currency = account.Currency
		t.Date, _ = date.Parse(day)
		for _, change := range changes {
			change(t)
		}
	})
}

func TestTransactionsNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.PostJSON(transactionsPath, transactionInput(nil)).AssertUnauthorized()

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).PostJSON(transactionsPath, transactionInput(nil)).AssertForbidden()
	client.AssertDatabaseCount("transactions", 0)
}

func TestUsersCanAddChangeAndDeleteTransactions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	dollars := createAccount(client, &organization, "Wise USD", "USD")
	euros := createAccount(client, &organization, "Wise EUR", "EUR")
	acme := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = "Acme" })
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	// The processor kept a fee of what the client paid...
	browser.PostJSON(transactionsPath, transactionInput(map[string]any{
		"date": "2026-05-20", "account_id": dollars.ID, "client_id": acme.ID, "counterparty": "Someone", "fee": 350,
	})).AssertRedirect("/income/llc/2026?quarter=2")
	browser.PostJSON(transactionsPath, transactionInput(map[string]any{
		"date": "2026-05-21", "type": "out", "currency": "MAD", "amount": 99300, "mad_rate": 9.93,
		"category": "software", "counterparty": "Hosting company",
	}))
	browser.PostJSON(transactionsPath, transactionInput(map[string]any{
		"date": "2026-05-22", "type": "transfer", "account_id": dollars.ID, "to_account_id": euros.ID,
		"amount": 50000, "to_amount": 46000, "client_id": acme.ID,
	}))

	browser.Get("/income/llc/2026").
		AssertInertia("income/Show").
		AssertProp("ledger.quarter", 4).
		AssertProp("ledger.entries.0.type", "transfer").
		AssertProp("ledger.entries.0.to_account_id", euros.ID).
		AssertProp("ledger.entries.0.to_amount", 46000).
		AssertProp("ledger.entries.0.category", nil).
		AssertProp("ledger.entries.0.client_id", nil).
		AssertProp("ledger.entries.1.account_id", nil).
		AssertProp("ledger.entries.1.currency", "MAD").
		AssertProp("ledger.entries.1.amount_usd", 10000).
		AssertProp("ledger.entries.1.name", "Hosting company").
		AssertProp("ledger.entries.2.name", "Acme").
		AssertProp("ledger.entries.2.counterparty", nil).
		AssertProp("ledger.entries.2.currency", "USD").
		AssertProp("ledger.entries.2.fee", 350).
		AssertProp("ledger.months.4", map[string]any{"revenue": 120000, "expenses": 10350, "profit": 109650, "withdrawals": 0}).
		AssertProp("ledger.profitAndLoss.revenue", []any{
			map[string]any{"category": "client_revenue", "label": "Client revenue", "amount": 120000},
		}).
		AssertProp("ledger.profitAndLoss.expenses", []any{
			map[string]any{"category": "software", "label": "Software and web hosting", "amount": 10000},
			map[string]any{"category": "bank_fees", "label": "Bank and payment fees", "amount": 350},
		}).
		AssertProp("ledger.owner.0.amount", 10000).
		AssertProp("ledger.accounts.0.name", "Wise EUR").
		AssertProp("ledger.accounts.0.balance", 46000).
		AssertProp("ledger.accounts.1.balance", 69650).
		AssertProp("ledger.lastRates.mad", 10).
		AssertProp("ledger.clients", []any{map[string]any{"id": acme.ID, "name": "Acme"}})

	income, err := model.Query[models.Transaction]().WhereEq("type", "in").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("%s/%d", transactionsPath, income.ID)
	browser.PatchJSON(path, transactionInput(map[string]any{"date": "2026-07-01", "account_id": euros.ID, "usd_rate": 1.1})).
		AssertRedirect("/income/llc/2026?quarter=3")
	client.AssertDatabaseHas("transactions", db.Values{
		"id": income.ID, "account_id": euros.ID, "currency": "EUR", "usd_rate": 1.1, "client_id": nil,
		"counterparty": "Acme", "fee": 0, "date": "2026-07-01",
	})

	browser.Delete(path).AssertRedirect("/income/llc/2026?quarter=3")
	client.AssertModelMissing(&income)
	client.AssertDatabaseCount("transactions", 2)
}

func TestTransactionsAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	dollars := createAccount(client, &organization, "Wise USD", "USD")
	euros := createAccount(client, &organization, "Wise EUR", "EUR")
	theirAccount := client.Create(factories.Account.For("organization", factories.Organization.For("user", factories.User)))
	theirClient := client.Create(factories.Client.For("user", factories.User))
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	transfer := map[string]any{"type": "transfer", "account_id": dollars.ID, "to_account_id": euros.ID, "to_amount": 900}
	paidByOwner := map[string]any{"type": "out", "currency": "USD", "category": "software"}

	for _, test := range []struct {
		values  map[string]any
		invalid string
	}{
		{map[string]any{"type": "gift"}, "type"},
		{map[string]any{"date": ""}, "date"},
		{map[string]any{"date": "2025-12-31"}, "date"},
		{map[string]any{"date": "2026-12-03"}, "date"},
		{map[string]any{}, "account_id"},
		{map[string]any{"account_id": theirAccount.ID}, "account_id"},
		{map[string]any{"account_id": dollars.ID, "amount": 0}, "amount"},
		{map[string]any{"account_id": dollars.ID, "fee": 120001}, "fee"},
		{map[string]any{"account_id": dollars.ID, "fee": -1}, "fee"},
		{map[string]any{"account_id": dollars.ID, "mad_rate": 0}, "mad_rate"},
		{map[string]any{"account_id": euros.ID}, "usd_rate"},
		{map[string]any{"account_id": dollars.ID, "category": nil}, "category"},
		{map[string]any{"account_id": dollars.ID, "category": "salary"}, "category"},
		{map[string]any{"account_id": dollars.ID, "category": "lottery"}, "category"},
		{map[string]any{"account_id": dollars.ID, "type": "out"}, "category"},
		{map[string]any{"account_id": dollars.ID, "client_id": theirClient.ID}, "client_id"},
		{merge(paidByOwner, map[string]any{"currency": nil}), "currency"},
		{merge(paidByOwner, map[string]any{"currency": "JPY"}), "currency"},
		{merge(paidByOwner, map[string]any{"category": "owner_withdrawal"}), "category"},
		{merge(transfer, map[string]any{"account_id": nil}), "account_id"},
		{merge(transfer, map[string]any{"to_account_id": nil}), "to_account_id"},
		{merge(transfer, map[string]any{"to_account_id": dollars.ID}), "to_account_id"},
		{merge(transfer, map[string]any{"to_amount": nil}), "to_amount"},
	} {
		browser.PostJSON(transactionsPath, transactionInput(test.values)).AssertInvalid(test.invalid)
	}

	client.AssertDatabaseCount("transactions", 0)

	// A draft may wait for its category, and somewhere else it's already tomorrow...
	browser.PostJSON(transactionsPath, transactionInput(map[string]any{
		"account_id": dollars.ID, "category": nil, "is_draft": true, "date": "2026-12-02",
	}))
	browser.PostJSON(transactionsPath, transactionInput(merge(paidByOwner, map[string]any{"currency": "EUR", "usd_rate": 1.1}))).AssertValid()
	browser.PostJSON(transactionsPath, transactionInput(merge(transfer, map[string]any{"category": "lottery"}))).AssertValid()
	client.AssertDatabaseCount("transactions", 3)
}

func merge(values ...map[string]any) map[string]any {
	merged := map[string]any{}
	for _, value := range values {
		for key, value := range value {
			merged[key] = value
		}
	}

	return merged
}

func TestTheLedgerAddsUpTheYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	dollars := createAccount(client, &organization, "Wise USD", "USD")
	euros := createAccount(client, &organization, "Wise EUR", "EUR")
	withCategory := func(category models.Category, kind models.TransactionType, amount int64) func(*models.Transaction) {
		return func(t *models.Transaction) {
			t.Category = &category
			t.Type = kind
			t.Amount = amount
		}
	}

	createTransaction(client, &dollars, "2026-03-10")
	createTransaction(client, &euros, "2026-04-10", func(t *models.Transaction) {
		t.Amount = 50000
		t.USDRate = 1.1
	})
	createTransaction(client, &dollars, "2026-05-10", withCategory(models.Refund, models.MoneyIn, 2000))
	createTransaction(client, &dollars, "2026-06-10", withCategory(models.Marketing, models.MoneyOut, 30000))
	createTransaction(client, &dollars, "2026-07-10", withCategory(models.OwnerWithdrawal, models.MoneyOut, 40000))
	createTransaction(client, &dollars, "2026-07-11", withCategory(models.OwnerLoan, models.MoneyIn, 10000))
	createTransaction(client, &dollars, "2026-07-12", withCategory(models.Cash, models.MoneyOut, 5000))
	createTransaction(client, &dollars, "2026-08-10", func(t *models.Transaction) { t.IsDraft = true })
	client.TravelTo(time.Date(2027, 5, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get("/income/llc/2026").
		AssertProp("ledger.months.2.revenue", 100000).
		AssertProp("ledger.months.3.revenue", 55000).
		AssertProp("ledger.months.4", map[string]any{"revenue": 0, "expenses": -2000, "profit": 2000, "withdrawals": 0}).
		AssertProp("ledger.months.5.expenses", 30000).
		AssertProp("ledger.months.6", map[string]any{"revenue": 0, "expenses": 0, "profit": 0, "withdrawals": 40000}).
		AssertProp("ledger.months.7.revenue", 0).
		AssertProp("ledger.profitMAD", 1270000).
		AssertProp("ledger.profitAndLoss.revenue.0.amount", 155000).
		AssertProp("ledger.profitAndLoss.expenses", []any{
			map[string]any{"category": "marketing", "label": "Marketing", "amount": 30000},
			map[string]any{"category": "refund", "label": "Refund of an expense", "amount": -2000},
		}).
		AssertProp("ledger.owner", []any{
			map[string]any{"category": "owner_contribution", "label": "Owner contribution", "amount": 0},
			map[string]any{"category": "owner_loan", "label": "Loan from the owner", "amount": 10000},
			map[string]any{"category": "owner_withdrawal", "label": "Owner withdrawal", "amount": 40000},
			map[string]any{"category": "owner_loan_repayment", "label": "Loan repaid to the owner", "amount": 0},
			map[string]any{"category": "owner_reimbursement", "label": "Reimbursement to the owner", "amount": 0},
		}).
		AssertProp("ledger.before", nil)

	// By the same day of 2026, it had what came in up to April...
	browser.Get("/income/llc/2027").
		AssertProp("ledger.entries", []any{}).
		AssertProp("ledger.quarter", 2).
		AssertProp("ledger.before.months.3.revenue", 55000).
		AssertProp("ledger.before.soFar.revenue", 155000).
		AssertProp("ledger.before.soFar.expenses", 0)
}

func TestBalancesComeFromTheTransactions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	account := client.Create(factories.Account.For("organization", &organization), func(a *models.Account) {
		a.Name = "Wise USD"
		a.OpeningBalance = 100000
		a.OpenedOn = &date.Date{Year: 2026, Month: time.March, Day: 1}
		a.StatementBalance = new(int64(150000))
		a.StatementOn = &date.Date{Year: 2026, Month: time.June, Day: 30}
	})
	unused := createAccount(client, &organization, "Payoneer", "USD")

	// What came before the opening date is in the opening balance, and a draft is money all the same...
	createTransaction(client, &account, "2026-02-01")
	createTransaction(client, &account, "2026-04-01", func(t *models.Transaction) {
		t.Amount = 60000
		t.Fee = 1000
	})
	createTransaction(client, &account, "2026-05-01", func(t *models.Transaction) {
		t.Amount = 5000
		t.IsDraft = true
	})
	createTransaction(client, &account, "2026-07-15", func(t *models.Transaction) {
		t.Type = models.MoneyOut
		t.Category = new(models.Software)
		t.Amount = 20000
	})
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get("/settings/llc").
		AssertProp("accounts.0.name", "Payoneer").
		AssertProp("accounts.0.balance", 0).
		AssertProp("accounts.0.statement_difference", nil).
		AssertProp("accounts.0.has_transactions", false).
		AssertProp("accounts.1.balance", 144000).
		AssertProp("accounts.1.statement_difference", -14000).
		AssertProp("accounts.1.has_transactions", true)
	browser.Get("/income/llc/2026").AssertProp("ledger.accounts.1.balance", 144000)

	browser.Delete(fmt.Sprintf("/settings/llc/accounts/%d", account.ID)).AssertInvalid("account")
	client.AssertModelExists(&account)
	browser.Delete(fmt.Sprintf("/settings/llc/accounts/%d", unused.ID)).AssertRedirect("/settings/llc")
	client.AssertModelMissing(&unused)
}

func TestMonthsCanBeLocked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	account := createAccount(client, &organization, "Wise USD", "USD")
	draft := createTransaction(client, &account, "2026-10-05", func(t *models.Transaction) {
		t.Category = nil
		t.IsDraft = true
	})
	november := createTransaction(client, &account, "2026-11-05")
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	draftPath := fmt.Sprintf("%s/%d", transactionsPath, draft.ID)
	novemberPath := fmt.Sprintf("%s/%d", transactionsPath, november.ID)

	browser.PutJSON("/income/llc/locked-months/2026/10", nil).AssertInvalid("month")
	client.AssertDatabaseCount("locked_months", 0)

	browser.PatchJSON(draftPath, transactionInput(map[string]any{"date": "2026-10-05", "account_id": account.ID}))
	browser.PutJSON("/income/llc/locked-months/2026/10", nil).AssertRedirect("/income/llc/2026?quarter=4")
	browser.PutJSON("/income/llc/locked-months/2026/10", nil)
	client.AssertDatabaseCount("locked_months", 1)
	browser.Get("/income/llc/2026").AssertProp("ledger.lockedMonths", []any{10})

	browser.PostJSON(transactionsPath, transactionInput(map[string]any{"date": "2026-10-20", "account_id": account.ID})).
		AssertInvalid("date")
	browser.PatchJSON(novemberPath, transactionInput(map[string]any{"date": "2026-10-20", "account_id": account.ID})).
		AssertInvalid("date")
	browser.PatchJSON(draftPath, transactionInput(map[string]any{"date": "2026-11-20", "account_id": account.ID})).
		AssertForbidden()
	browser.Delete(draftPath).AssertForbidden()
	client.AssertDatabaseHas("transactions", db.Values{"id": draft.ID, "date": "2026-10-05"})

	for _, path := range []string{"2025/12", "2026/13", "2027/1", "2026/now"} {
		browser.PutJSON("/income/llc/locked-months/"+path, nil).AssertNotFound()
	}

	browser.Delete("/income/llc/locked-months/2026/10").AssertRedirect("/income/llc/2026?quarter=4")
	browser.Delete(draftPath)
	client.AssertModelMissing(&draft).AssertDatabaseCount("locked_months", 0)
}

func TestFilingsHaveDeadlines(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Organization.For("user", &user), func(o *models.Organization) {
		o.FormedOn = &date.Date{Year: 2026, Month: time.September, Day: 21}
		o.AgentRenewsOn = &date.Date{Year: 2026, Month: time.December, Day: 15}
	})
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get("/income/llc/2026").
		AssertProp("ledger.formedOn", "2026-09-21").
		AssertProp("ledger.filings.0", map[string]any{
			"deadline": "form_5472", "label": "Form 5472 and pro forma 1120", "year": 2026,
			"due_on": "2027-04-15", "extended_to": "2027-10-15", "last": nil,
		}).
		AssertProp("ledger.filings.1.year", 2027).
		AssertProp("ledger.filings.1.due_on", "2027-09-01").
		AssertProp("ledger.filings.1.extended_to", nil).
		AssertProp("ledger.filings.2.year", 2026).
		AssertProp("ledger.filings.2.due_on", "2026-12-15")

	browser.PutJSON("/income/llc/filings/form_5472/2026", map[string]any{"filed_on": "2026-12-03"}).AssertInvalid("filed_on")
	for _, path := range []string{"form_5472/2025", "boi/2026", "annual_report/2026", "form_5472/2028"} {
		browser.PutJSON("/income/llc/filings/"+path, map[string]any{"filed_on": "2026-11-30"}).AssertNotFound()
	}

	browser.PutJSON("/income/llc/filings/form_5472/2026", map[string]any{"filed_on": "2026-11-30"})
	browser.PutJSON("/income/llc/filings/agent_renewal/2026", map[string]any{"filed_on": "2026-11-30"})

	// April 15 of 2028 is a Saturday...
	browser.Get("/income/llc/2026").
		AssertProp("ledger.filings.0.year", 2027).
		AssertProp("ledger.filings.0.due_on", "2028-04-17").
		AssertProp("ledger.filings.0.last.filed_on", "2026-11-30").
		AssertProp("ledger.filings.2.due_on", "2027-12-15").
		AssertProp("ledger.filings.2.last.year", 2026)

	browser.Delete("/income/llc/filings/form_5472/2026")
	browser.Get("/income/llc/2026").AssertProp("ledger.filings.0.year", 2026)
	client.AssertDatabaseCount("filings", 1)

	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/income/llc/2026").
		AssertProp("ledger.filings", []any{}).
		AssertProp("ledger.formedOn", nil)
}

func TestUsersCantSeeOrChangeTheTransactionsOfOthers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirAccount := client.Create(factories.Account.For("organization", factories.Organization.For("user", factories.User)))
	theirs := createTransaction(client, &theirAccount, "2026-03-10")
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)
	path := fmt.Sprintf("%s/%d", transactionsPath, theirs.ID)

	browser.Get("/income/llc/2026").AssertProp("ledger.entries", []any{}).AssertProp("ledger.accounts", []any{})
	browser.PatchJSON(path, transactionInput(nil)).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&theirs)
}

func TestSearchFindsTransactions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.Account.For("organization", factories.Organization.For("user", &user)))
	createTransaction(client, &account, "2026-03-10", func(t *models.Transaction) { t.Description = new("Website redesign") })
	theirAccount := client.Create(factories.Account.For("organization", factories.Organization.For("user", factories.User)))
	createTransaction(client, &theirAccount, "2026-03-10", func(t *models.Transaction) { t.Description = new("Their website") })
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "website", "LLC transactions: Website redesign, Mar 10, 2026")
	assertFinds(t, browser, "client revenue", "LLC transactions: Website redesign, Mar 10, 2026")
	browser.GetJSON("/search?q=redesign").AssertJSONPath("7.entries.0.url", "/income/llc/2026?quarter=1")
}
