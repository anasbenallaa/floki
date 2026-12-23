package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const wiseSyncPath = "/income/llc/wise-sync"

func withWise() laraveltest.Option {
	return laraveltest.Env(map[string]string{"WISE_API_TOKEN": "wise_secret", "WISE_PROFILE_ID": "", "WISE_SYNC_FROM": ""})
}

// daysAgo keeps the movements inside the days that a sync reads, whenever the tests run.
func daysAgo(days int) string {
	return time.Now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
}

func wiseLine(kind, reference, day string, amount, fee float64, details map[string]any) map[string]any {
	if kind == "DEBIT" {
		amount = -amount
	}

	return map[string]any{
		"type": kind, "date": day + "T10:00:00.000000Z", "referenceNumber": reference,
		"amount":    map[string]any{"value": amount, "currency": "USD"},
		"totalFees": map[string]any{"value": fee, "currency": "USD"},
		"details":   details,
	}
}

func wiseCard(merchant string) map[string]any {
	return map[string]any{"type": "CARD", "merchant": map[string]any{"name": merchant}}
}

func fakeWise(client *laraveltest.Client, balance float64, lines ...map[string]any) *httpclienttest.Fake {
	return httpclienttest.New(client).
		Respond("https://api.wise.com/v2/profiles", httpclienttest.JSON([]any{
			map[string]any{"id": 1, "type": "PERSONAL"}, map[string]any{"id": 2, "type": "BUSINESS"},
		})).
		Respond("https://api.wise.com/v4/profiles/2/balances*", httpclienttest.JSON([]any{
			map[string]any{"id": 7, "currency": "USD"},
		})).
		Respond("https://api.wise.com/v1/profiles/2/balance-statements/7/statement.json*", httpclienttest.JSON(map[string]any{
			"transactions":          lines,
			"endOfStatementBalance": map[string]any{"value": balance, "currency": "USD"},
		})).
		PreventStrayRequests()
}

func wiseBooks(client *laraveltest.Client) (models.User, models.Organization, models.Account) {
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user), func(o *models.Organization) {
		o.Type = models.LLC
		o.OwnerName = new("Jane Owner")
	})
	account := createAccount(client, &organization, "Wise USD", "USD")
	account.Provider = new(models.Wise)
	if err := model.Save(client.Context(), &account); err != nil {
		panic(err)
	}

	return user, organization, account
}

// wrote is a transaction that was written by hand.
func wrote(client *laraveltest.Client, account *models.Account, day string, kind models.TransactionType, amount int64, category models.Category, name, note string) models.Transaction {
	return createTransaction(client, account, day, func(t *models.Transaction) {
		t.Type, t.Amount, t.Category, t.Counterparty, t.MADRate = kind, amount, &category, &name, 9.928
		if note != "" {
			t.Note = &note
		}
	})
}

func ledgerRows(t *testing.T, client *laraveltest.Client, account models.Account) []string {
	t.Helper()

	transactions, err := model.Query[models.Transaction]().WhereEq("account_id", account.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	var rows []string
	for _, transaction := range transactions {
		category, note, name := "draft", "", ""
		if transaction.Category != nil {
			category = string(*transaction.Category)
		}
		if transaction.Note != nil {
			note = *transaction.Note
		}
		if transaction.Counterparty != nil {
			name = *transaction.Counterparty
		}
		rows = append(rows, fmt.Sprintf("%s %s %d %s %s [%s] %v", transaction.Date, transaction.Type, transaction.Amount, category, name, note, transaction.IsDraft))
	}

	return rows
}

func TestWiseSyncAddsOnlyWhatIsNew(t *testing.T) {
	client := tests.New(t, withWise())
	user, _, account := wiseBooks(client)

	// What was there before, with and without the Wise ID.
	wrote(client, &account, daysAgo(10), models.MoneyOut, 500, models.Software, "OpenAI", "CARD_TRANSACTION-1")
	wrote(client, &account, daysAgo(9), models.MoneyOut, 105, models.Software, "Apple", "")
	wrote(client, &account, daysAgo(12), models.MoneyOut, 38000, models.ContractServices, "HASSAN GOUNAINE", "TRANSFER-9")
	wrote(client, &account, daysAgo(40), models.MoneyIn, 100, models.OwnerContribution, "ANAS BENALLA", "TRANSFER-8")
	before := ledgerRows(t, client, account)

	fake := fakeWise(client, 12.34,
		// Written by hand already: the first says so, the second only has the amount, a day apart.
		wiseLine("DEBIT", "CARD-1", daysAgo(10), 5, 0, wiseCard("OpenAI")),
		wiseLine("DEBIT", "CARD-2", daysAgo(8), 1.05, 0, wiseCard("Apple")),
		// A second charge of the same amount is new.
		wiseLine("DEBIT", "CARD-3", daysAgo(8), 1.05, 0, wiseCard("Apple")),
		wiseLine("DEBIT", "CARD_TRANSACTION-4", daysAgo(3), 7, 0, wiseCard("Unknown Shop")),
		wiseLine("DEBIT", "TRANSFER-5", daysAgo(2), 397.69, 11.17, map[string]any{
			"type": "TRANSFER", "recipient": map[string]any{"name": "Hassan Gounaine"},
		}),
		wiseLine("CREDIT", "TRANSFER-6", daysAgo(1), 8, 0.41, map[string]any{"type": "MONEY_ADDED"}),
		// Older than what a sync adds.
		wiseLine("DEBIT", "CARD-7", daysAgo(32), 3, 0, wiseCard("Apple")),
	)

	browser := client.ActingAs(&user)
	browser.Post(wiseSyncPath, nil).AssertOK()

	want := append(before,
		daysAgo(8)+" out 105 software Apple [CARD_TRANSACTION-3] false",
		daysAgo(3)+" out 700 draft Unknown Shop [CARD_TRANSACTION-4] true",
		daysAgo(2)+" out 38652 contract_services Hassan Gounaine [TRANSFER-5] false",
		daysAgo(2)+" out 1117 bank_fees Wise [Transfer fee · TRANSFER-5] false",
		daysAgo(1)+" in 841 owner_contribution ANAS BENALLA [TRANSFER-6] false",
		daysAgo(1)+" out 41 bank_fees Wise [Top-up fee · TRANSFER-6] false",
	)
	assertRows := func() {
		t.Helper()
		got := ledgerRows(t, client, account)
		// The stored values of the categories are read from the models, so only the rows themselves are compared.
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("the books have:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	assertRows()
	fake.AssertSent(func(req *httpclienttest.Request) bool { return req.HasHeader("Authorization", "Bearer wise_secret") })

	// Again, and after a transaction from Wise was deleted: nothing is added.
	browser.Post(wiseSyncPath, nil).AssertOK()
	assertRows()
	if _, err := model.Query[models.Transaction]().WhereEq("note", "CARD_TRANSACTION-4").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	want = append(want[:len(before)+1], want[len(before)+2:]...)
	browser.Post(wiseSyncPath, nil).AssertOK()
	assertRows()

	browser.Get("/income/llc/" + fmt.Sprint(time.Now().Year())).
		AssertProp("ledger.wise.connected", true).
		AssertProp("ledger.wise.report.added", 0).
		AssertProp("ledger.wise.report.balances.0.wise", 1234)
}

func TestWiseSyncLeavesLockedMonthsAlone(t *testing.T) {
	client := tests.New(t, withWise())
	user, organization, account := wiseBooks(client)
	day, _ := date.Parse(daysAgo(20))
	if _, err := db.Table("locked_months").InsertOrIgnore(client.Context(), db.Values{
		"organization_id": organization.ID, "year": day.Year, "month": int(day.Month), "created_at": time.Now(), "updated_at": time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	fakeWise(client, 0, wiseLine("DEBIT", "CARD-1", daysAgo(20), 5, 0, wiseCard("OpenAI")))

	client.ActingAs(&user).Post(wiseSyncPath, nil).AssertOK()

	if rows := ledgerRows(t, client, account); len(rows) != 0 {
		t.Errorf("added %v", rows)
	}
}

func TestWiseSyncRunsByItselfEveryThreeDays(t *testing.T) {
	client := tests.New(t, withWise())
	wiseBooks(client)
	fakeWise(client, 0)
	syncs := func() int {
		count, err := model.Query[models.WiseSync]().Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return count
	}

	for range 2 {
		if err := actions.SyncWiseWhenDue(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := syncs(); got != 1 {
		t.Fatalf("synced %d times", got)
	}

	if _, err := db.Table("wise_syncs").Update(client.Context(), db.Values{"created_at": time.Now().Add(-73 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncWiseWhenDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := syncs(); got != 2 {
		t.Fatalf("synced %d times", got)
	}
}

func TestWiseSyncSaysWhatWentWrong(t *testing.T) {
	client := tests.New(t, withWise())
	user, _, account := wiseBooks(client)
	httpclienttest.New(client).
		Respond("https://api.wise.com/*", httpclienttest.Status(401)).
		PreventStrayRequests()

	browser := client.ActingAs(&user)
	browser.Post(wiseSyncPath, nil).AssertOK()

	browser.Get("/income/llc/"+fmt.Sprint(time.Now().Year())).
		AssertProp("ledger.wise.report.error", "Wise refused the API token. Check that WISE_API_TOKEN is a token that's still active.")
	if rows := ledgerRows(t, client, account); len(rows) != 0 {
		t.Errorf("added %v", rows)
	}
}
