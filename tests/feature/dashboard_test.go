package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToLogInFromProtectedPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/dashboard", "/settings/profile", "/settings/password"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestTheDashboardSharesTheUserWithoutSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token").
		AssertPropMissing("auth.user.dashboard_cards")
}

// card is how a card is on the dashboard, as its props have it.
func card(id, size string, hidden bool) map[string]any {
	return map[string]any{"id": id, "size": size, "hidden": hidden}
}

var defaultCards = []any{
	card("income", "large", false),
	card("uptime", "small", false),
	card("cashflow", "medium", false),
	card("expenses", "medium", false),
	card("clients", "small", false),
	card("llc", "large", false),
	card("spending", "small", false),
	card("vault", "large", false),
}

func TestTheDashboardStartsWithEveryCardAndLoadsThemAfterRendering(t *testing.T) {
	client := tests.New(t, withoutUptimeKuma())
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("cards", defaultCards).
		AssertProp("uptimeConnected", false).
		AssertDeferred("income", "expenses", "ledger", "logins").
		AssertPropMissing("income").
		AssertPropMissing("uptime").
		LoadDeferredProps().
		AssertProp("income.clients", []any{}).
		AssertProp("income.before", nil).
		AssertProp("expenses.lines", []any{}).
		AssertProp("logins", []any{}).
		AssertPropMissing("uptime")
}

func TestTheDashboardAddsUpTheYearOfBothOrganizations(t *testing.T) {
	client := tests.New(t, withoutUptimeKuma())
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 5, 15, 12, 0, 0, 0, time.UTC))

	selfEmployed := client.Create(factories.Organization.State(factories.SelfEmployed).For("user", &user))
	for _, paid := range []struct {
		day    string
		client string
		amount int64
	}{
		{"2025-12-31", "Old", 99999},
		{"2026-02-01", "Sara", 40000},
		{"2026-05-15", "Sara", 10000},
		{"2026-05-16", "Atlas", 20000},
		{"2027-01-10", "Sara", 100000},
		{"2027-03-05", "Atlas", 50000},
		{"2027-03-20", "Sara", 30000},
	} {
		client.Create(factories.Income.For("organization", &selfEmployed), func(i *models.Income) {
			i.ReceivedOn, _ = date.Parse(paid.day)
			i.ClientName = &paid.client
			i.Amount = paid.amount
		})
	}

	monthly := func(amount int64) []int64 {
		amounts := make([]int64, 12)
		for i := range amounts {
			amounts[i] = amount
		}

		return amounts
	}
	for year, lines := range map[int][]models.ExpenseLine{
		2026: {{ID: "a", Type: models.FixedExpense, Name: "Rent", Amounts: monthly(100000)}},
		2027: {
			{ID: "a", Type: models.FixedExpense, Name: "Rent", Amounts: monthly(300000)},
			{ID: "b", Type: models.VariableExpense, Name: "Food", Amounts: monthly(50000)},
		},
	} {
		client.Create(factories.ExpenseSheet.For("organization", &selfEmployed), func(s *models.ExpenseSheet) {
			s.Year = year
			s.Lines = db.NewJSON(lines)
		})
	}

	llc := client.Create(factories.Organization.For("user", &user))
	account := createAccount(client, &llc, "Bank", "USD")
	createTransaction(client, &account, "2026-03-10", func(t *models.Transaction) { t.Amount = 50000 })
	createTransaction(client, &account, "2026-06-10", func(t *models.Transaction) { t.Amount = 70000 })
	createTransaction(client, &account, "2027-02-10")
	createTransaction(client, &account, "2027-02-12", func(t *models.Transaction) {
		t.Type = models.MoneyOut
		t.Category = new(models.Software)
		t.Amount = 20000
	})
	createTransaction(client, &account, "2027-04-01", func(t *models.Transaction) { t.IsDraft = true })

	client.ActingAs(&user).Get("/dashboard").
		LoadDeferredProps().
		AssertProp("income.months", []int64{100000, 0, 80000, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("income.before", map[string]any{
			"months": []int64{0, 40000, 0, 0, 30000, 0, 0, 0, 0, 0, 0, 0},
			"soFar":  50000,
		}).
		AssertProp("income.clients", []any{
			map[string]any{"name": "Sara", "amount": 130000},
			map[string]any{"name": "Atlas", "amount": 50000},
		}).
		AssertProp("expenses.lines.0.name", "Rent").
		AssertProp("expenses.lines.1.amounts.0", 50000).
		AssertProp("expenses.loans", make([]int64, 12)).
		AssertProp("expenses.before", map[string]any{"months": monthly(100000), "soFar": 500000}).
		AssertProp("ledger.revenue", []int64{0, 100000, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("ledger.expenses", []int64{0, 20000, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("ledger.profitMAD", []int64{0, 800000, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}).
		AssertProp("ledger.before.soFar", 50000).
		AssertProp("ledger.beforeMAD.months.5", 700000)

	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/dashboard").
		LoadDeferredProps().
		AssertProp("income.months", make([]int64, 12)).
		AssertProp("expenses.lines", []any{}).
		AssertProp("ledger.before", nil)
}

func TestTheDashboardHasShortcutsToTheVaultWithoutPasswords(t *testing.T) {
	client := tests.New(t, withoutUptimeKuma())
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 5, 1, 12, 0, 0, 0, time.UTC))
	older := client.Create(factories.Login.For("user", &user), func(l *models.Login) {
		l.Websites = db.NewJSON([]string{"old.example.com"})
	})
	client.TravelTo(time.Date(2027, 5, 2, 12, 0, 0, 0, time.UTC))
	newer := client.Create(factories.Login.For("user", &user), func(l *models.Login) {
		l.Websites = db.NewJSON([]string{"new.example.com", "shop.example.com"})
		l.Username = nil
	})
	client.Create(factories.Login.For("user", factories.User))

	client.ActingAs(&user).Get("/dashboard").
		LoadDeferredProps().
		AssertProp("logins", []any{
			map[string]any{"id": newer.ID, "websites": []string{"new.example.com", "shop.example.com"}, "username": nil},
			map[string]any{"id": older.ID, "websites": []string{"old.example.com"}, "username": *older.Username},
		})
}

func TestTheDashboardLoadsUptimeOnlyWhenUptimeKumaIsConnected(t *testing.T) {
	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).
		Respond("https://status.example.com/metrics", httpclienttest.Text(metrics)).
		PreventStrayRequests()
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("uptimeConnected", true).
		AssertDeferred("uptime").
		LoadDeferredGroups("uptime").
		AssertProp("uptime.problem", "").
		AssertProp("uptime.monitors.0.name", "Server")
}

// saveCards arranges the dashboard, and refreshes the user, as the next request would read them from the session.
func saveCards(t *testing.T, client *laraveltest.Client, user *models.User, cards ...any) {
	t.Helper()

	client.ActingAs(user).PutJSON("/dashboard/cards", map[string]any{"cards": cards}).AssertValid()
	if err := model.Refresh(client.Context(), user); err != nil {
		t.Fatal(err)
	}
}

func TestUsersCanArrangeTheirDashboard(t *testing.T) {
	client := tests.New(t, withoutUptimeKuma())
	user := client.Create(factories.User)

	saveCards(t, client, &user,
		card("llc", "small", false),
		card("vault", "full", true),
		card("llc", "full", false),
	)

	page := client.ActingAs(&user).Get("/dashboard").
		AssertProp("cards", []any{
			card("llc", "small", false),
			card("vault", "full", true),
			card("income", "large", false),
			card("uptime", "small", false),
			card("cashflow", "medium", false),
			card("expenses", "medium", false),
			card("clients", "small", false),
			card("spending", "small", false),
		}).
		AssertDeferred("income", "expenses", "ledger").
		LoadDeferredProps().
		AssertProp("ledger.revenue", make([]int64, 12)).
		AssertPropMissing("logins")

	saveCards(t, client, &user, card("vault", "full", false))
	page.ReloadOnly("cards", "logins").
		AssertProp("cards.0", card("vault", "full", false)).
		AssertProp("logins", []any{})

	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/dashboard").AssertProp("cards", defaultCards)
}

func TestTheDashboardLeavesOutCardsThatAreGone(t *testing.T) {
	client := tests.New(t, withoutUptimeKuma())
	user := client.Create(factories.User, func(u *models.User) {
		u.DashboardCards = new(db.NewJSON([]models.DashboardCard{
			{ID: "overview", Size: models.FullCard},
			{ID: models.VaultCard, Size: models.SmallCard},
		}))
	})

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("cards.0", card("vault", "small", false)).
		AssertProp("cards.1", card("income", "large", false))
}

func TestTheDashboardOnlyTakesCardsThatExist(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PutJSON("/dashboard/cards", map[string]any{"cards": []any{}}).AssertInvalid("cards")
	browser.PutJSON("/dashboard/cards", map[string]any{"cards": []any{card("weather", "small", false)}}).
		AssertInvalid("cards.0.id")
	browser.PutJSON("/dashboard/cards", map[string]any{"cards": []any{card("vault", "huge", false)}}).
		AssertInvalid("cards.0.size")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "dashboard_cards": nil})
}

func TestUsersCanResetTheirDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	saveCards(t, client, &user, card("vault", "full", true))

	client.ActingAs(&user).DeleteJSON("/dashboard/cards").AssertFlash("toast", "Dashboard reset")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "dashboard_cards": nil})
}
