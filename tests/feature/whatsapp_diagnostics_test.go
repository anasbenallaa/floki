package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/whatsapp"
)

func TestTheDiagnosticsPageReportsEmbeddedEngineHealth(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	gw.setSnapshot(number.SessionID, whatsapp.Snapshot{
		ID:     number.SessionID,
		Status: whatsapp.StatusConnected,
		Phone:  "212600000000",
	})

	client.ActingAs(&user).Get("/whatsapp/diagnostics").
		AssertOK().
		AssertInertia("whatsapp/Diagnostics").
		AssertProp("checks.0.name", "Embedded WhatsApp engine").
		AssertProp("checks.0.status", "ok").
		AssertProp("checks.1.name", "Linked numbers").
		AssertProp("checks.1.status", "ok").
		AssertProp("checks.2.name", "Outbound queue").
		AssertProp("checks.2.status", "ok").
		AssertProp("numbers.0.session_id", number.SessionID).
		AssertProp("numbers.0.engine_status", "connected")
}

func TestTheDiagnosticsPageReportsRestoreErrorsAndFailedSends(t *testing.T) {
	client, gw := whatsappApp(t)
	gw.restoreErr = errors.New("postgres unavailable")
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)

	chat := models.WhatsappChat{WhatsappNumberID: number.ID, ChatJID: "212600000001@s.whatsapp.net"}
	if err := model.Create(client.Context(), &chat); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.WhatsappMessage{
		WhatsappNumberID: number.ID,
		WhatsappChatID:   chat.ID,
		Direction:        models.MessageOut,
		Body:             "Failed text",
		Kind:             whatsapp.KindText,
		SentAt:           client.Now(),
		Status:           models.MessageFailed,
		Error:            new("recipient invalid"),
	}); err != nil {
		t.Fatal(err)
	}
	_ = db.Table("whatsapp_numbers")

	client.ActingAs(&user).Get("/whatsapp/diagnostics").
		AssertOK().
		AssertInertia("whatsapp/Diagnostics").
		AssertProp("checks.0.status", "failed").
		AssertProp("checks.2.status", "warning")
}
