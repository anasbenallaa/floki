package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// The files are made up, but have everything that the exports of the old Console app do.
var consoleData = laraveltest.Env(map[string]string{"CONSOLE_SEED_DIR": "tests/feature/testdata/console"})

func clientNamed(t *testing.T, client *laraveltest.Client, name string) models.Client {
	t.Helper()

	found, err := model.Query[models.Client]().WhereEq("name", name).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestSeedingAddsTheClientsAndTheIncomeOfConsoleWithTheirInvoices(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Seed("console-income")
	client.Seed("console-income")

	acme, sara := clientNamed(t, client, "Acme Studio LLC"), clientNamed(t, client, "Sara Example")
	client.AssertDatabaseCount("clients", 3)
	client.AssertDatabaseHas("clients", db.Values{
		"id": acme.ID, "user_id": user.ID, "type": "company", "status": "active", "country": "US",
		"email": "billing@acme.example", "address": "1 Example Way",
	})
	if acme.Identifiers.V["ein"] != "12-3456789" || sara.Identifiers.V["cin"] != "AB123456" {
		t.Errorf("identifiers are %v and %v", acme.Identifiers.V, sara.Identifiers.V)
	}

	// Three invoices were paid and one wasn't. The entry without an invoice is income alone.
	client.AssertDatabaseCount("invoices", 4)
	client.AssertDatabaseCount("incomes", 4)
	client.AssertDatabaseHas("invoices", db.Values{"number": "2026001", "client_id": sara.ID, "issued_on": "2026-01-05"})
	client.AssertDatabaseHas("invoices", db.Values{"number": "2026002", "client_id": acme.ID, "issued_on": "2026-08-04"})
	client.AssertDatabaseHas("invoices", db.Values{"number": "2026003", "client_id": sara.ID})
	client.AssertDatabaseHas("invoices", db.Values{"number": "2026004", "client_id": nil, "client_name": "Someone Else", "income_id": nil})

	browser := client.ActingAs(&user)
	// They come newest first, so the last one added is the first.
	browser.Get("/invoices").
		AssertProp("invoices.3.number", "2026001").
		AssertProp("invoices.2.number", "2026002").
		AssertProp("invoices.3.total", 120000).
		AssertProp("invoices.3.lines.1.description", "Landing page").
		AssertProp("invoices.3.proforma", false).
		AssertProp("invoices.1.total", 25050).
		AssertProp("invoices.1.lines.0.quantity", 2.5).
		AssertProp("invoices.0.proforma", true)

	// Each income is its invoice's, with the amount that the books had, which was rounded for the second.
	invoice, err := model.Query[models.Invoice]().WhereEq("number", "2026002").With("income").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if invoice.Total() != 875647 || invoice.Income.Amount != 875700 || invoice.Income.ClientID == nil || *invoice.Income.ClientID != acme.ID {
		t.Errorf("invoice of %d with income of %d for %v", invoice.Total(), invoice.Income.Amount, invoice.Income.ClientID)
	}

	client.AssertDatabaseHas("incomes", db.Values{
		"client_name": "Own Company", "amount": 120000, "received_on": "2026-11-02",
	})
	client.AssertDatabaseCount("seed_records", 1)

	browser.Get("/income/self-employed/2026?quarter=4").
		AssertOK().
		AssertProp("books.entries.3.name", "Own Company").
		AssertProp("books.entries.3.amount", 120000).
		AssertProp("books.entries.3.received_on", "2026-11-02").
		AssertProp("books.entries.3.invoice", nil).
		AssertProp("books.quarters.3.revenue", 120000)
}

func TestSeedingLeavesTheClientsAndInvoicesThatThereAreAlone(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	mine := client.Create(factories.Client.For("user", &user), func(c *models.Client) { c.Name = " sara  example" })
	existing := createInvoice(client, &organization, "2026001")

	client.Seed("console-income")

	client.AssertDatabaseCount("clients", 3)
	client.AssertDatabaseHas("clients", db.Values{"id": mine.ID, "name": mine.Name})
	client.AssertDatabaseHas("invoices", db.Values{"id": existing.ID, "number": "2026001", "client_id": nil})
	client.AssertDatabaseCount("invoices", 4)
	client.AssertDatabaseCount("incomes", 4)
	client.AssertDatabaseHas("invoices", db.Values{"number": "2026003", "client_id": mine.ID})
}

func TestSeedingAddsTheExpensesOfConsoleWithTheAmountOfEachMonth(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Seed("console-expenses")
	client.Seed("console-expenses")

	client.AssertDatabaseCount("expense_sheets", 1)
	// The category of income isn't an expense.
	client.ActingAs(&user).Get("/expenses/self-employed/2026").
		AssertProp("latest.lines.0.name", "Internet Bill").
		AssertProp("latest.lines.0.type", "fixed").
		AssertProp("latest.lines.0.amounts", []int{25000, 20050, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("latest.lines.1.name", "Coffee").
		AssertProp("latest.lines.1.type", "variable").
		AssertProp("latest.lines.1.amounts", []int{0, 0, 4505, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertPropMissing("latest.lines.2")
}

func TestSeedingKeepsTheExpenseLinesThatThereAre(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	browser := client.ActingAs(&user)
	browser.PutJSON("/expenses/self-employed/2026", map[string]any{"lines": []any{expenseLine(map[string]any{"name": "internet bill"})}})

	client.Seed("console-expenses")

	browser.Get("/expenses/self-employed/2026").
		AssertProp("latest.lines.0.name", "internet bill").
		AssertProp("latest.lines.1.name", "Coffee").
		AssertPropMissing("latest.lines.2")
}

func TestSeedingAddsTheAccountsAndTransactionsOfTheLLC(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Seed("console-llc")
	client.Seed("console-llc")

	// The account for what the owner pays personally isn't one, and a transfer is one transaction for both its rows.
	client.AssertDatabaseCount("accounts", 2)
	client.AssertDatabaseCount("transactions", 8)
	client.AssertDatabaseCount("seed_records", 8)

	organization, err := model.Query[models.Organization]().WhereEq("user_id", user.ID).WhereEq("type", models.LLC).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	balances, err := actions.FindAccounts(client.Context(), &organization)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]int64{}
	for _, account := range balances {
		got[account.Name] = account.Balance
	}

	if got["Wise USD"] != 19836 || got["Stripe"] != -8145 || len(got) != 2 {
		t.Errorf("balances are %v", got)
	}

	acme := clientNamed(t, client, "Acme Studio LLC")
	wise, err := model.Query[models.Account]().WhereEq("name", "Wise USD").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stripe, err := model.Query[models.Account]().WhereEq("name", "Stripe").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if wise.Type != models.BankAccount || *wise.Provider != models.Wise || stripe.Type != models.PaymentProcessor {
		t.Errorf("accounts are %v and %v", wise, stripe)
	}

	client.AssertDatabaseHas("transactions", db.Values{
		"type": "in", "date": "2026-10-31", "account_id": wise.ID, "amount": 16000, "category": "client_revenue",
		"client_id": acme.ID, "counterparty": nil, "mad_rate": 9.928, "is_draft": false,
	})
	client.AssertDatabaseHas("transactions", db.Values{
		"type": "in", "amount": 1010, "fee": 35, "category": "other_income", "counterparty": "Someone",
	})
	client.AssertDatabaseHas("transactions", db.Values{
		"type": "out", "amount": 5000, "category": "owner_withdrawal", "date": "2026-11-03",
	})
	client.AssertDatabaseHas("transactions", db.Values{
		"type": "transfer", "account_id": stripe.ID, "to_account_id": wise.ID, "amount": 8145, "to_amount": 8145, "category": nil,
	})

	// October was locked in the source, and November wasn't.
	client.AssertDatabaseCount("locked_months", 1)
	client.AssertDatabaseHas("locked_months", db.Values{"organization_id": organization.ID, "year": 2026, "month": 10})

	// The expenses are what went out, in dollars, without what the owner took.
	client.ActingAs(&user).Get("/expenses/llc/2026").
		AssertProp("latest.lines.0.name", "Software and web hosting").
		AssertProp("latest.lines.0.amounts", []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 1234, 0, 0}).
		AssertProp("latest.lines.1.name", "Marketing").
		AssertProp("latest.lines.1.amounts", []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 2000, 0, 0}).
		AssertProp("latest.lines.2.name", "Bank and payment fees").
		AssertProp("latest.lines.2.amounts", []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 150, 0}).
		AssertPropMissing("latest.lines.3")
}

func TestSeedingTheLLCAddsATransactionThatWasDeletedAndKeepsTheOnesThatThereAre(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	organization := client.Create(factories.Organization.For("user", &user))
	wise := client.Create(factories.Account.For("organization", &organization), func(a *models.Account) { a.Name = "Wise USD" })

	client.Seed("console-llc")
	client.AssertDatabaseCount("accounts", 2)
	client.AssertDatabaseHas("accounts", db.Values{"id": wise.ID, "opening_balance": wise.OpeningBalance})

	if _, err := db.Table("transactions").Where("description", "=", "FEE-1").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Seed("console-llc")

	client.AssertDatabaseCount("transactions", 8)
	client.AssertDatabaseCount("seed_records", 8)
}

func TestSeedingEverythingOfConsoleTwiceAddsNothingTheSecondTime(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)

	client.Seed("console")
	client.Seed("console")

	client.AssertDatabaseCount("clients", 3)
	client.AssertDatabaseCount("invoices", 4)
	client.AssertDatabaseCount("incomes", 4)
	client.AssertDatabaseCount("accounts", 2)
	client.AssertDatabaseCount("transactions", 8)
	client.AssertDatabaseCount("expense_sheets", 2)
	client.AssertDatabaseCount("loans", 3)
	client.AssertDatabaseCount("loan_payments", 4)
}

func TestSeedingAddsIncomeWithoutAnInvoiceThatWasDeleted(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	client.Seed("console-income")

	if _, err := db.Table("incomes").Where("client_name", "=", "Own Company").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Seed("console-income")

	client.AssertDatabaseCount("incomes", 4)
	client.AssertDatabaseHas("incomes", db.Values{"client_name": "Own Company", "amount": 120000, "received_on": "2026-11-02"})
}

func TestTheConsoleSeedersUseTheEmbeddedFilesWhenTheDirectoryIsMissing(t *testing.T) {
	client := tests.New(t, seedUser, laraveltest.Env(map[string]string{"CONSOLE_SEED_DIR": "missing"}))

	client.Seed("console")

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com"})
	client.AssertDatabaseCount("clients", 17)
	client.AssertDatabaseCount("invoices", 44)
	client.AssertDatabaseCount("incomes", 45)
	client.AssertDatabaseCount("transactions", 78)
	client.AssertDatabaseCount("loans", 16)
	client.AssertDatabaseCount("loan_payments", 16)
}

func TestTheConsoleSeedersSeedTheUserBeforeReadingTheirFiles(t *testing.T) {
	client := tests.New(t, seedUser, laraveltest.Env(map[string]string{"CONSOLE_SEED_DIR": "missing"}))

	client.Seed("console-expenses")

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com"})
	client.AssertDatabaseCount("expense_sheets", 1)
}

func TestSeedingAddsTheCreditsAndDebtsOfConsoleWithTheirRepayments(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)

	client.Seed("console-loans")
	client.Seed("console-loans")

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com"})
	client.AssertDatabaseCount("loans", 3)
	client.AssertDatabaseCount("loan_payments", 4)
	client.AssertDatabaseHas("loans", db.Values{
		"type": "lent", "name": "Omar", "amount": 100000, "date": "2026-03-10",
		"due_on": "2026-12-31", "note": "For a car",
	})
	client.AssertDatabaseHas("loans", db.Values{
		"type": "lent", "name": "Sara", "amount": 20000, "date": "2026-08-26",
		"due_on": "2026-10-31", "note": nil,
	})
	client.AssertDatabaseHas("loans", db.Values{
		"type": "borrowed", "name": "Bank", "amount": 500050, "date": "2026-01-15",
		"due_on": "2027-01-31", "note": "Laptop",
	})
	client.AssertDatabaseHas("loan_payments", db.Values{"amount": 30000, "date": "2026-05-02", "note": "Cash"})
	client.AssertDatabaseHas("loan_payments", db.Values{"amount": 50000, "date": "2026-03-15", "note": "Transfer"})

	user, err := model.Query[models.User]().WhereEq("email", "taylor@example.com").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser := client.ActingAs(&user)
	browser.Get("/loans?type=lent").
		AssertProp("loans.0.name", "Sara").
		AssertProp("loans.1.name", "Omar").
		AssertProp("loans.1.amount", 100000).
		AssertProp("loans.1.due_on", "2026-12-31").
		AssertProp("loans.1.note", "For a car").
		AssertPropMissing("loans.2")
	browser.Get("/loans?type=borrowed").
		AssertProp("loans.0.name", "Bank").
		AssertProp("loans.0.amount", 500050).
		AssertProp("loans.0.due_on", "2027-01-31").
		AssertProp("loans.0.note", "Laptop").
		AssertPropMissing("loans.1")
}

func TestSeedingLeavesTheLoansThatThereAreAloneAndAddsAMissingPayment(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })
	organization := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	note := "Mine"
	existing := client.Create(factories.Loan.For("organization", &organization), func(l *models.Loan) {
		l.Type = models.Lent
		l.Name = "Omar"
		l.Amount = 100000
		l.Date = date.Date{Year: 2026, Month: time.March, Day: 10}
		l.Note = &note
	})

	client.Seed("console-loans")

	client.AssertDatabaseCount("loans", 3)
	client.AssertDatabaseHas("loans", db.Values{"id": existing.ID, "note": "Mine"})
	client.AssertDatabaseHas("loan_payments", db.Values{"loan_id": existing.ID, "amount": 30000, "date": "2026-05-02"})
}

func TestSeedingAddsALoanAndAPaymentThatWereDeleted(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	client.Seed("console-loans")

	if _, err := db.Table("loans").Where("name", "=", "Sara").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("loan_payments").Where("note", "=", "Transfer").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Seed("console-loans")

	client.AssertDatabaseCount("loans", 3)
	client.AssertDatabaseCount("loan_payments", 4)
	client.AssertDatabaseHas("loans", db.Values{"name": "Sara", "amount": 20000})
	client.AssertDatabaseHas("loan_payments", db.Values{"note": "Transfer", "amount": 50000})
}

func TestSeedingTheLLCFillsInWhenTheCompanyWasFormedAndItsIDInWyomingWithoutChangingTheOnesThatThereAre(t *testing.T) {
	client := tests.New(t, seedUser, consoleData)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.Seed("console-llc")
	client.Seed("console-llc")
	client.AssertDatabaseHas("organizations", db.Values{
		"user_id": user.ID, "type": "llc", "formed_on": "2026-09-16", "wyoming_filing_id": "2026-002082558",
	})

	if _, err := db.Table("organizations").Update(client.Context(), db.Values{"formed_on": "2026-10-01", "wyoming_filing_id": "mine"}); err != nil {
		t.Fatal(err)
	}

	client.Seed("console-llc")
	client.AssertDatabaseHas("organizations", db.Values{"user_id": user.ID, "formed_on": "2026-10-01", "wyoming_filing_id": "mine"})
}
