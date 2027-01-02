package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPersonalExpensesWebCRUDAndTotals(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 1, 2, 14, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	// /expenses/personal redirects to current month in Africa/Casablanca.
	browser.Get("/expenses/personal").AssertProp("year", 2027).AssertProp("month", 1)

	// Add entries across two days (one omitting date -> defaults to today 2027-01-02).
	browser.PostJSON("/expenses/personal", map[string]any{
		"date":   "2027-01-01",
		"label":  "Gheda",
		"amount": 2000,
	}).AssertOK()
	browser.PostJSON("/expenses/personal", map[string]any{
		"date":   "2027-01-01",
		"label":  "Taxi",
		"amount": 2000,
		"note":   "To downtown",
	}).AssertOK()
	browser.PostJSON("/expenses/personal", map[string]any{
		"date":   "2027-01-01",
		"label":  "L3cha",
		"amount": 4400,
	}).AssertOK()
	browser.PostJSON("/expenses/personal", map[string]any{
		"label":  "Coffee",
		"amount": 1500,
	}).AssertOK()

	// Verify grouped newest-day-first with daily totals and month total.
	browser.Get("/expenses/personal/2027/1").
		AssertOK().
		AssertProp("year", 2027).
		AssertProp("month", 1).
		AssertProp("today", "2027-01-02").
		AssertProp("currency", "MAD").
		AssertProp("total", 9900).
		AssertProp("count", 4).
		AssertProp("days.0.date", "2027-01-02").
		AssertProp("days.0.total", 1500).
		AssertProp("days.0.entries.0.label", "Coffee").
		AssertProp("days.1.date", "2027-01-01").
		AssertProp("days.1.total", 8400).
		AssertProp("days.1.entries.0.label", "Gheda").
		AssertProp("days.1.entries.1.label", "Taxi").
		AssertProp("days.1.entries.2.label", "L3cha")

	// Update an entry and verify totals recalculate.
	entries, err := model.Related[models.PersonalExpense](&user, "personal_expenses").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(entries))
	}

	browser.PatchJSON(fmt.Sprintf("/expenses/personal/%d", entries[0].ID), map[string]any{
		"date":   "2027-01-01",
		"label":  "Gheda updated",
		"amount": 2500,
		"note":   "With juice",
	}).AssertOK()

	browser.Get("/expenses/personal/2027/1").
		AssertProp("total", 10400).
		AssertProp("days.1.total", 8900).
		AssertProp("days.1.entries.0.label", "Gheda updated")

	// Ownership: another user cannot see, update, or delete this user's entries.
	other := client.Create(factories.User)
	otherBrowser := client.ActingAs(&other)
	otherBrowser.Get("/expenses/personal/2027/1").
		AssertOK().
		AssertProp("total", 0).
		AssertProp("count", 0)
	otherBrowser.PatchJSON(fmt.Sprintf("/expenses/personal/%d", entries[0].ID), map[string]any{
		"date":   "2027-01-01",
		"label":  "Hacked",
		"amount": 100,
	}).AssertNotFound()
	otherBrowser.Delete(fmt.Sprintf("/expenses/personal/%d", entries[0].ID)).AssertNotFound()

	// Owner can delete.
	browser.Delete(fmt.Sprintf("/expenses/personal/%d", entries[0].ID)).AssertOK()
	client.AssertDatabaseCount("personal_expenses", 3)
}

func TestPersonalExpensesDoNotAffectBusinessTotals(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC))
	browser := client.ActingAs(&user)

	// Log personal expenses.
	browser.PostJSON("/expenses/personal", map[string]any{
		"date":   "2027-01-15",
		"label":  "Taxi",
		"amount": 50000,
	}).AssertOK()

	// Self-employed and LLC expense sheets remain completely untouched.
	browser.Get("/expenses/self-employed/2027").AssertOK().AssertProp("latest", nil)
	browser.Get("/expenses/llc/2027").AssertOK().AssertProp("latest", nil)
	client.AssertDatabaseCount("expense_sheets", 0)

	// Self-employed and LLC income pages remain untouched.
	browser.Get("/income/self-employed/2027").AssertOK()
	browser.Get("/income/llc/2027").AssertOK()
}

func TestPersonalExpensesMobileAPIAndOwnership(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client.TravelTo(time.Date(2027, 1, 1, 22, 0, 0, 0, time.UTC))

	// Unauthenticated request is rejected.
	client.GetJSON("/api/v1/expenses/personal").AssertUnauthorized()

	phone := mobileApp(t, client, &user)
	otherPhone := mobileApp(t, client, &other)

	// Create entries via mobile API (one omitting date -> defaults to 2027-01-01).
	created := phone.PostJSON("/api/v1/expenses/personal", map[string]any{
		"label":  "Taxi",
		"amount": 2000,
	}).AssertCreated().JSON[models.PersonalExpense]()

	if created.ID == 0 || created.Date.String() != "2027-01-01" || created.Amount != 2000 {
		t.Fatalf("unexpected created entry: %+v", created)
	}

	phone.PostJSON("/api/v1/expenses/personal", map[string]any{
		"date":   "2027-01-01",
		"label":  "Gheda",
		"amount": 4400,
	}).AssertCreated()

	// List by month returns grouped days + totals + recent labels.
	type mobileSummary struct {
		Year         int      `json:"year"`
		Month        int      `json:"month"`
		Currency     string   `json:"currency"`
		Total        int64    `json:"total"`
		Count        int      `json:"count"`
		RecentLabels []string `json:"recent_labels"`
		Days         []struct {
			Date    string                   `json:"date"`
			Total   int64                    `json:"total"`
			Entries []models.PersonalExpense `json:"entries"`
		} `json:"days"`
	}
	summary := phone.GetJSON("/api/v1/expenses/personal?year=2027&month=1").
		AssertOK().
		JSON[mobileSummary]()

	if summary.Total != 6400 || summary.Count != 2 || len(summary.Days) != 1 || summary.Days[0].Total != 6400 {
		t.Fatalf("unexpected mobile summary: %+v", summary)
	}
	if len(summary.RecentLabels) != 2 {
		t.Fatalf("expected 2 recent labels, got %v", summary.RecentLabels)
	}

	// Update via PUT.
	updated := phone.PutJSON(fmt.Sprintf("/api/v1/expenses/personal/%d", created.ID), map[string]any{
		"date":   "2027-01-01",
		"label":  "Taxi dar",
		"amount": 400,
	}).AssertOK().JSON[models.PersonalExpense]()
	if updated.Label != "Taxi dar" || updated.Amount != 400 {
		t.Fatalf("unexpected updated entry: %+v", updated)
	}

	// Other user cannot read, update, or delete.
	otherSummary := otherPhone.GetJSON("/api/v1/expenses/personal?year=2027&month=1").
		AssertOK().
		JSON[mobileSummary]()
	if otherSummary.Total != 0 || otherSummary.Count != 0 {
		t.Fatalf("other user saw entries: %+v", otherSummary)
	}
	otherPhone.PutJSON(fmt.Sprintf("/api/v1/expenses/personal/%d", created.ID), map[string]any{
		"label":  "Nope",
		"amount": 100,
	}).AssertNotFound()
	otherPhone.Delete(fmt.Sprintf("/api/v1/expenses/personal/%d", created.ID)).AssertNotFound()

	// Owner deletes entry.
	phone.Delete(fmt.Sprintf("/api/v1/expenses/personal/%d", created.ID)).AssertNoContent()
	client.AssertDatabaseCount("personal_expenses", 1)
}
