package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func expenseLine(values map[string]any) map[string]any {
	line := map[string]any{
		"id": "a", "type": "fixed", "name": "Internet", "amounts": make([]int, 12),
		"repeats": map[string]any{"amount": 25000, "every": 1, "from": 0},
	}
	for key, value := range values {
		line[key] = value
	}

	return line
}

func TestExpensesNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/expenses/llc/2026").AssertRedirect("/login")

	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })
	client.ActingAs(&user).Get("/expenses/llc/2026").AssertRedirect("/email/verify")
}

func TestExpensesOpenOnTheCurrentYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2028, 3, 1, 12, 0, 0, 0, time.UTC))

	client.ActingAs(&user).Get("/expenses").AssertRedirect("/expenses/self-employed/2028")
}

func TestExpensesHaveTheYearsFrom2026ToTheNextOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	browser.Get("/expenses/llc/2028").
		AssertInertia("expenses/Edit").
		AssertProp("organization", "llc").
		AssertProp("year", 2028).
		AssertProp("firstYear", 2026).
		AssertProp("lastYear", 2028).
		AssertProp("latest", nil)

	for _, path := range []string{"/expenses/llc/2025", "/expenses/llc/2029", "/expenses/llc/now", "/expenses/bank/2027"} {
		browser.Get(path).AssertNotFound()
		browser.PutJSON(path, map[string]any{"lines": []any{}}).AssertNotFound()
	}
}

func TestEveryOrganizationHasItsOwnExpensesInAYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	internet := expenseLine(map[string]any{"amounts": []int{25000, 25000, 60050, 0, 0, 0, 0, 0, 0, 0, 0, -100}})
	hosting := expenseLine(map[string]any{"id": "b", "type": "variable", "name": "Hosting", "repeats": nil})

	browser.PutJSON("/expenses/self-employed/2026", map[string]any{"lines": []any{hosting}}).
		AssertProp("latest.lines.0.name", "Hosting").
		AssertProp("latest.lines.0.repeats", nil)
	browser.PutJSON("/expenses/self-employed/2026", map[string]any{"lines": []any{internet, hosting}}).
		AssertProp("latest.year", 2026).
		AssertProp("latest.lines.0.type", "fixed").
		AssertProp("latest.lines.0.amounts.2", 60050).
		AssertProp("latest.lines.0.amounts.11", -100).
		AssertProp("latest.lines.0.repeats", map[string]any{"amount": 25000, "every": 1, "from": 0}).
		AssertProp("latest.lines.1.name", "Hosting")
	browser.PutJSON("/expenses/llc/2026", map[string]any{"lines": []any{hosting}}).
		AssertProp("latest.lines.0.name", "Hosting")

	browser.Get("/expenses/self-employed/2026").AssertProp("latest.lines.0.name", "Internet")
	client.AssertDatabaseCount("expense_sheets", 2)

	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/expenses/self-employed/2026").AssertProp("latest", nil)
}

func TestAnEmptyYearGetsTheLastOneBeforeIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization := client.Create(factories.Organization.For("user", &user))
	client.TravelTo(time.Date(2029, 1, 1, 12, 0, 0, 0, time.UTC))

	for year, lines := range map[int][]models.ExpenseLine{
		2026: {{ID: "a", Name: "Old"}},
		2027: {{ID: "a", Name: "Newer"}},
		2028: {},
		2030: {{ID: "a", Name: "Later"}},
	} {
		client.Create(factories.ExpenseSheet.For("organization", &organization), func(s *models.ExpenseSheet) {
			s.Year = year
			s.Lines = db.NewJSON(lines)
		})
	}

	for path, year := range map[string]int{"2026": 2026, "2027": 2027, "2028": 2027, "2029": 2027, "2030": 2030} {
		client.ActingAs(&user).Get("/expenses/llc/"+path).AssertProp("latest.year", year)
	}
}

func TestExpensesAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for field, line := range map[string]map[string]any{
		"lines.0.id":            {"id": ""},
		"lines.0.type":          {"type": "gift"},
		"lines.0.name":          {"name": " "},
		"lines.0.amounts":       {"amounts": make([]int, 11)},
		"lines.0.amounts.0":     {"amounts": append([]int{2_000_000_000_000_000}, make([]int, 11)...)},
		"lines.0.repeats.every": {"repeats": map[string]any{"amount": 1, "every": 0, "from": 0}},
		"lines.0.repeats.from":  {"repeats": map[string]any{"amount": 1, "every": 1, "from": 12}},
	} {
		client.ActingAs(&user).
			PutJSON("/expenses/llc/2026", map[string]any{"lines": []any{expenseLine(line)}}).
			AssertInvalid(field)
	}

	client.ActingAs(&user).PutJSON("/expenses/llc/2026", map[string]any{}).AssertInvalid("lines")
	client.ActingAs(&user).
		PutJSON("/expenses/llc/2026", map[string]any{"lines": []any{expenseLine(map[string]any{"name": strings.Repeat("a", 101)})}}).
		AssertInvalid("lines.0.name")
	client.AssertDatabaseCount("expense_sheets", 0)
}

func TestSearchFindsExpenses(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	named := func(name string) func(*models.ExpenseSheet) {
		return func(s *models.ExpenseSheet) { s.Lines.V[0].Name = name }
	}
	client.Create(factories.ExpenseSheet.For("organization", factories.Organization.For("user", &user)), named("Cloud hosting"))
	client.Create(factories.ExpenseSheet.For("organization", factories.Organization.For("user", factories.User)), named("Cloud storage"))
	browser := client.ActingAs(&user)

	assertFinds(t, browser, "cloud", "Expenses: Cloud hosting, LLC, 2026")
	assertFinds(t, browser, "variable 2026", "Expenses: Cloud hosting, LLC, 2026")
	browser.GetJSON("/search?q=cloud").AssertJSONPath("9.entries.0.url", "/expenses/llc/2026")
}
