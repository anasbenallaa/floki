package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
	"app/wasla"
)

func TestWaslaPostsWebhooksToFlokisContainerNameWhateverAppURLIs(t *testing.T) {
	// In production the host check trusts APP_URL's host only, and Wasla posts to http://<container>:8000/webhooks/wasla...
	client := tests.New(t, laraveltest.Env(map[string]string{
		"WASLA_URL": waslaURL, "WASLA_SECRET": waslaSecret, "APP_ENV": "production", "APP_URL": "https://floki.example.com",
	}))
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)

	client.Get("/login").AssertStatus(http.StatusBadRequest)
	postWebhook(t, client, incoming(number.SessionID, "WA-1", "212600000001@s.whatsapp.net", "Salam", client.Now())).AssertOK()
	client.AssertDatabaseCount("whatsapp_messages", 1)
}

func TestTheDiagnosticsPageSaysWhatBreaksTheLinkWithWasla(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)

	// Wasla answers, but doesn't take Floki's signature: the secrets differ, and the page names the reason.
	httpclienttest.New(client).
		Respond(waslaURL+"/up", httpclienttest.Status(http.StatusOK)).
		Respond(waslaURL+"/api/v1/sessions", httpclienttest.JSON(map[string]any{
			"message": "Invalid signature.", "reason": "signature: signature does not match",
		}).WithStatus(http.StatusUnauthorized)).
		PreventStrayRequests()

	client.ActingAs(&user).Get("/whatsapp/diagnostics").
		AssertOK().
		AssertInertia("whatsapp/Diagnostics").
		AssertProp("checks.1.status", "ok").
		AssertProp("checks.2.name", "Wasla accepts Floki's signature").
		AssertProp("checks.2.status", "failed").
		AssertProp("checks.2.detail", "Wasla answered 401: Invalid signature. (signature: signature does not match).").
		AssertProp("checks.2.fix", "WASLA_SECRET isn't the same in Floki and in Wasla (or has stray spaces or quotes)").
		AssertProp("numbers.0.session_id", number.SessionID)
}

func TestRefusedWebhooksAreRememberedWithTheirReason(t *testing.T) {
	client := whatsappApp(t)
	body := []byte(`{}`)

	withHeaders(client, wasla.Headers("another-secret", client.Now(), http.MethodPost, "/webhooks/wasla", body)).
		PostBody("/webhooks/wasla", "application/json", body).AssertUnauthorized()

	rejected, count := wasla.LastRejection()
	if rejected == nil || count == 0 || !strings.Contains(rejected.Reason, "does not match") {
		t.Fatalf("the refused webhook wasn't kept with its reason: %+v (%d)", rejected, count)
	}
}
