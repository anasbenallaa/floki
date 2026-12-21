package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/whatsapp"
)

func id(n int64) string { return strconv.FormatInt(n, 10) }

func TestSendPageShowsNumbersAndTheOutboundLog(t *testing.T) {
	client, _ := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)

	browser := client.NewBrowser().ActingAs(&user)
	browser.Upload("/whatsapp/send", url.Values{
		"number_id": {id(number.ID)}, "to": {"+212 600-111222"}, "kind": {"text"}, "text": {"Hello"},
	}).AssertRedirect("/whatsapp/send")

	// A message that came in isn't part of the log of sent messages.
	chat, err := model.Query[models.WhatsappChat]().WhereEq("whatsapp_number_id", number.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	incoming := models.WhatsappMessage{
		WhatsappNumberID: number.ID, WhatsappChatID: chat.ID, Direction: models.MessageIn,
		Body: "Hi", Kind: "text", Status: models.MessageReceived, SentAt: chat.CreatedAt,
	}
	if err := model.Create(client.Context(), &incoming); err != nil {
		t.Fatal(err)
	}

	browser.Get("/whatsapp/send").
		AssertOK().
		AssertInertia("whatsapp/Send").
		AssertProp("defaultNumberId", number.ID).
		AssertProp("numbers.0.name", "Support").
		AssertProp("numbers.0.status", models.NumberConnected).
		AssertProp("log.total", 1).
		AssertProp("log.data.0.body", "Hello").
		AssertProp("log.data.0.status", models.MessageQueued).
		AssertProp("log.data.0.recipient", "+212600111222").
		AssertProp("log.data.0.sender.name", "Support").
		AssertProp("log.data.0.kind", "text")

	browser.Get("/whatsapp/send?status=failed").AssertProp("log.total", 0)
	browser.Get("/whatsapp/send?status=queued&number="+id(number.ID)).AssertProp("log.total", 1)

	other := client.Create(factories.User)
	client.NewBrowser().ActingAs(&other).Get("/whatsapp/send").
		AssertOK().
		AssertProp("log.total", 0).
		AssertProp("numbers", []any{}).
		AssertProp("defaultNumberId", nil)
}

func TestSendPageQueuesTextImageAndInvoiceLikeTheAPI(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	browser := client.NewBrowser().ActingAs(&user)

	browser.Upload("/whatsapp/send", url.Values{
		"number_id": {id(number.ID)}, "to": {"212600111222"}, "kind": {"text"}, "text": {"Salam"},
	}).AssertRedirect("/whatsapp/send").
		AssertFlash("toast", "Message queued to +212600111222. It goes out from Support in its turn.")

	browser.Upload("/whatsapp/send", url.Values{
		"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"image"}, "text": {"Look"},
	}, webtest.File{Field: "file", Name: "photo.png", Content: samplePNG(t)}).AssertRedirect("/whatsapp/send")

	browser.Upload("/whatsapp/send", url.Values{
		"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"document"},
		"text": {"Bonjour, veuillez trouver ci-joint votre facture. Merci."},
	}, webtest.File{Field: "file", Name: "facture-2026047.pdf", Content: []byte("%PDF-1.4 invoice")}).
		AssertRedirect("/whatsapp/send")

	if len(gw.uploads) != 2 || gw.uploads[0].Kind != whatsapp.MediaImage || gw.uploads[1].Kind != whatsapp.MediaDocument {
		t.Fatalf("expected the image and the invoice uploaded before queueing, got %+v", gw.uploads)
	}

	messages, err := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_number_id", number.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 3 {
		t.Fatalf("expected 3 queued messages, got %d", len(messages))
	}
	for _, message := range messages {
		if message.Status != models.MessageQueued || message.Direction != models.MessageOut || message.ScheduledAt == nil {
			t.Fatalf("expected a paced queued outbound message, got %+v", message)
		}
		if message.WhatsappClientID != nil {
			t.Fatalf("a message sent from the page isn't from an API key")
		}
	}
	if messages[1].Kind != "image" || messages[1].Body != "Look" {
		t.Fatalf("expected an image with its caption, got %+v", messages[1])
	}
	if messages[2].Kind != "document" || messages[2].Media == nil || messages[2].Media.V.FileName != "facture-2026047.pdf" {
		t.Fatalf("expected the invoice document with its file name, got %+v", messages[2])
	}

	if err := actions.ProcessOutboundWhatsAppMessages(client.Context()); err != nil {
		t.Fatal(err)
	}

	browser.Get("/whatsapp/send").AssertProp("log.total", 3).
		AssertProp("log.data.0.kind", "document").
		AssertProp("log.data.0.media.file_name", "facture-2026047.pdf").
		AssertProp("log.data.2.status", models.MessageSent).
		AssertProp("log.data.0.status", models.MessageQueued)
}

func TestSendPageRefusesBadInputAndNumbersThatArentConnected(t *testing.T) {
	client, _ := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	browser := client.NewBrowser().ActingAs(&user)

	refuse := func(field string, values url.Values, files ...webtest.File) {
		t.Helper()
		browser.Upload("/whatsapp/send", values, files...).AssertInvalid(field)
	}

	refuse("to", url.Values{"number_id": {id(number.ID)}, "to": {"not a phone"}, "kind": {"text"}, "text": {"Hi"}})
	refuse("text", url.Values{"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"text"}, "text": {""}})
	refuse("file", url.Values{"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"image"}})
	refuse("file", url.Values{"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"document"}})
	refuse("file", url.Values{"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"image"}},
		webtest.File{Field: "file", Name: "facture.pdf", Content: []byte("%PDF-1.4")})

	other := client.Create(factories.User)
	_, foreign := linkedNumber(client, &other)
	refuse("number_id", url.Values{"number_id": {id(foreign.ID)}, "to": {"+212600111222"}, "kind": {"text"}, "text": {"Hi"}})

	for _, status := range []string{models.NumberDisconnected, models.NumberLoggedOut} {
		if err := model.Update(client.Context(), &number, db.Values{"status": status}); err != nil {
			t.Fatal(err)
		}
		refuse("number_id", url.Values{"number_id": {id(number.ID)}, "to": {"+212600111222"}, "kind": {"text"}, "text": {"Hi"}})
	}

	count, err := model.Query[models.WhatsappMessage]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("refused sends must not queue anything, found %d", count)
	}

	browser.Get("/whatsapp/send").AssertProp("defaultNumberId", nil)

	client.NewBrowser().Get("/whatsapp/send").AssertRedirect("/login")
}
