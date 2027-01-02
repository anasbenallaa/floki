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

func TestActivityPagesIncludeExactEventTimes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	at := time.Date(2026, 12, 30, 23, 30, 0, 0, time.UTC)

	for _, owner := range []models.User{user, other} {
		mcp := models.MCPAuditLog{
			UserID: owner.ID, ServerName: "prod", ToolName: "list_applications",
			Access: "read", Status: "ok", CreatedAt: at, UpdatedAt: at,
		}
		if err := model.Create(client.Context(), &mcp); err != nil {
			t.Fatal(err)
		}
		mobile := models.MobileAudit{UserID: &owner.ID, Event: "device_added", IP: "192.0.2.10", CreatedAt: at, UpdatedAt: at}
		if err := model.Create(client.Context(), &mobile); err != nil {
			t.Fatal(err)
		}
	}

	browser := client.ActingAs(&user)
	browser.Get("/settings/mcp-servers").
		AssertPropCount("auditLogs", 1).
		AssertProp("auditLogs.0.tool_name", "list_applications").
		AssertProp("auditLogs.0.created_at", "2026-12-30T23:30:00Z")
	browser.Get("/settings/devices").
		AssertPropCount("history", 1).
		AssertProp("history.0.event", "Device added").
		AssertProp("history.0.created_at", "2026-12-30T23:30:00Z")
}

func TestLLCIncomeIncludesRecentSyncHistory(t *testing.T) {
	client := tests.New(t, withWise())
	user, organization, _ := wiseBooks(client)
	_, otherOrganization, _ := wiseBooks(client)

	stripe := createAccount(client, &organization, "Stripe USD", "USD")
	stripe.Provider = new(models.Stripe)
	if err := model.Save(client.Context(), &stripe); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 12; i++ {
		report := fmt.Sprintf(`{"added":%d,"drafts":0,"skipped":[],"balances":[]}`, i)
		sync := models.WiseSync{OrganizationID: organization.ID, Report: report}
		if err := model.Create(client.Context(), &sync); err != nil {
			t.Fatal(err)
		}
		event := models.StripeSync{
			OrganizationID: organization.ID,
			EventID:        fmt.Sprintf("evt_%d", i),
			EventType:      "payout.paid",
			Report:         fmt.Sprintf(`{"eventType":"payout.paid","added":%d,"drafts":0,"skipped":[]}`, i),
		}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}
	foreign := models.WiseSync{OrganizationID: otherOrganization.ID, Report: `{"added":99,"skipped":[],"balances":[]}`}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/income/llc/"+fmt.Sprint(time.Now().Year())).
		AssertPropCount("ledger.wise.history", 10).
		AssertProp("ledger.wise.history.0.report.added", 11).
		AssertProp("ledger.wise.history.9.report.added", 2).
		AssertProp("ledger.wise.report.added", 11).
		AssertPropCount("ledger.stripe.history", 10).
		AssertProp("ledger.stripe.history.0.eventId", "evt_11").
		AssertProp("ledger.stripe.report.added", 11)
}
