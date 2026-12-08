package feature_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/wasla"
)

const (
	waslaURL    = "http://wasla.internal:8000"
	waslaSecret = "wasla-test-secret"
)

func whatsappApp(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"WASLA_URL": waslaURL, "WASLA_SECRET": waslaSecret}))
}

// linkedNumber gives a user a client with a number that's linked to WhatsApp.
func linkedNumber(client *laraveltest.Client, user *models.User) (models.WhatsappClient, models.WhatsappNumber) {
	owner := client.Create(factories.WhatsappClient.For("user", user))
	number := client.Create(factories.WhatsappNumber.For("user", user).For("whatsapp_client", &owner))

	return owner, number
}

func signedHeaders(body []byte, at time.Time) map[string]string {
	return wasla.Headers(waslaSecret, at, http.MethodPost, "/webhooks/wasla", body)
}

func withHeaders(client *laraveltest.Client, headers map[string]string) *laraveltest.Client {
	for name, value := range headers {
		client = client.WithHeader(name, value)
	}

	return client
}

func signedWebhook(client *laraveltest.Client, body []byte, at time.Time) *webtest.Response {
	return withHeaders(client, signedHeaders(body, at)).PostBody("/webhooks/wasla", "application/json", body)
}

func postWebhook(t *testing.T, client *laraveltest.Client, event map[string]any) *webtest.Response {
	t.Helper()

	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}

	return signedWebhook(client, body, client.Now())
}

// event is a webhook of Wasla, as its docs/API.md describes them.
func event(kind, id, session string, at time.Time, data map[string]any) map[string]any {
	return map[string]any{"id": id, "type": kind, "session": session, "occurred_at": at, "data": data}
}

func incoming(session, id, chat, text string, at time.Time) map[string]any {
	return event("message", "evt-"+id, session, at, map[string]any{
		"id": id, "chat": chat, "chat_phone": "212600000001", "sender": chat, "sender_phone": "212600000001",
		"push_name": "Salim", "text": text, "kind": "text", "is_group": false, "from_me": false, "timestamp": at,
		"history": false,
	})
}

func messagesOf(t *testing.T, client *laraveltest.Client, number models.WhatsappNumber) []models.WhatsappMessage {
	t.Helper()

	messages, err := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_number_id", number.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return messages
}

func TestWaslaWebhooksMustBeSignedFreshAndOnce(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	body, _ := json.Marshal(incoming(number.SessionID, "WA-1", "212600000001@s.whatsapp.net", "Salam", client.Now()))
	post := func(c *laraveltest.Client, payload []byte) *webtest.Response {
		return c.PostBody("/webhooks/wasla", "application/json", payload)
	}

	post(client, body).AssertUnauthorized()
	post(withHeaders(client, map[string]string{
		wasla.TimestampHeader: "1", wasla.NonceHeader: wasla.NewNonce(), wasla.SignatureHeader: "sha256=00",
	}), body).AssertUnauthorized()
	post(withHeaders(client, wasla.Headers("another-secret", client.Now(), http.MethodPost, "/webhooks/wasla", body)), body).
		AssertUnauthorized()
	// The signature covers the method and the path, so one made for another endpoint doesn't work here...
	post(withHeaders(client, wasla.Headers(waslaSecret, client.Now(), http.MethodPost, "/api/v1/sessions", body)), body).
		AssertUnauthorized()

	tampered, _ := json.Marshal(incoming(number.SessionID, "WA-1", "212600000001@s.whatsapp.net", "Changed", client.Now()))
	post(withHeaders(client, signedHeaders(body, client.Now())), tampered).AssertUnauthorized()

	signedWebhook(client, body, client.Now().Add(-6*time.Minute)).AssertUnauthorized()
	signedWebhook(client, body, client.Now().Add(6*time.Minute)).AssertUnauthorized()
	client.AssertDatabaseCount("whatsapp_messages", 0)

	// Each nonce is good once: a captured request can't be played again, even while it's fresh.
	captured := withHeaders(client, signedHeaders(body, client.Now()))
	post(captured, body).AssertOK()
	post(captured, body).AssertUnauthorized().AssertJSONPath("reason", "replayed nonce")
	client.AssertDatabaseCount("whatsapp_messages", 1)
}

func TestWaslaRetriesAreAppliedOnce(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	retried := incoming(number.SessionID, "WA-1", "212600000001@s.whatsapp.net", "Salam", client.Now())

	postWebhook(t, client, retried).AssertOK().AssertJSONPath("duplicate", false)
	// Wasla signs each attempt again, so a retry passes the signature, and the event's ID tells it apart...
	client.Travel(30 * time.Second)
	postWebhook(t, client, retried).AssertOK().AssertJSONPath("duplicate", true)

	client.AssertDatabaseCount("wasla_webhook_events", 1)
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"whatsapp_number_id": number.ID, "unread_count": 1})
}

func TestWebhooksNeedASecret(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"WASLA_URL": waslaURL, "WASLA_SECRET": ""}))
	body := []byte(`{"type":"message"}`)

	signedWebhook(client, body, client.Now()).AssertServiceUnavailable()
}

func TestIncomingMessagesAreKeptOnceAndMakeTheChatUnread(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	event := incoming(number.SessionID, "WA-1", chat, "Salam, wach kayn chi jdid?", client.Now())

	postWebhook(t, client, event).AssertOK()
	// Wasla delivers at least once, so the same event may come again later...
	client.Travel(time.Second)
	postWebhook(t, client, event).AssertOK()
	client.Travel(time.Second)
	postWebhook(t, client, incoming(number.SessionID, "WA-2", chat, "Ana f tri9", client.Now())).AssertOK()

	messages := messagesOf(t, client, number)
	if len(messages) != 2 || messages[0].Body != "Salam, wach kayn chi jdid?" || messages[0].Direction != models.MessageIn ||
		*messages[0].SenderName != "Salim" || messages[0].Status != models.MessageReceived {
		t.Fatalf("the incoming messages weren't kept once each: %+v", messages)
	}
	client.AssertDatabaseHas("whatsapp_chats", db.Values{
		"whatsapp_number_id": number.ID, "chat_jid": chat, "name": "Salim", "unread_count": 2, "last_message_preview": "Ana f tri9",
	})
}

func TestEventsOfOneNumberNeverReachAnother(t *testing.T) {
	client := whatsappApp(t)
	anas := client.Create(factories.User)
	other := client.Create(factories.User)
	_, first := linkedNumber(client, &anas)
	_, second := linkedNumber(client, &anas)
	_, stranger := linkedNumber(client, &other)
	chat := "212600000001@s.whatsapp.net"

	postWebhook(t, client, incoming(first.SessionID, "WA-1", chat, "For the first number", client.Now())).AssertOK()
	client.Travel(time.Second)
	// WhatsApp IDs are only unique within a number, so the same ID on another number is another message...
	postWebhook(t, client, incoming(second.SessionID, "WA-1", chat, "For the second number", client.Now())).AssertOK()

	if got := messagesOf(t, client, first); len(got) != 1 || got[0].Body != "For the first number" {
		t.Errorf("the first number has %+v", got)
	}
	if got := messagesOf(t, client, second); len(got) != 1 || got[0].Body != "For the second number" {
		t.Errorf("the second number has %+v", got)
	}
	if got := messagesOf(t, client, stranger); len(got) != 0 {
		t.Errorf("another user's number got %+v", got)
	}
	client.AssertDatabaseCount("whatsapp_chats", 2)

	var firstChat models.WhatsappChat
	firstChat, err := model.Query[models.WhatsappChat]().WhereEq("whatsapp_number_id", first.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser := client.ActingAs(&anas)
	browser.Get(client.Route("whatsapp-chats.show", "number", first.ID, "chat", firstChat.ID)).
		AssertOK().
		AssertSee("For the first number").
		AssertDontSee("For the second number")
	browser.Get(client.Route("whatsapp-chats.show", "number", second.ID, "chat", firstChat.ID)).AssertNotFound()
	browser.Get(client.Route("whatsapp-chats.index", "number", second.ID)).
		AssertDontSee("For the first number")

	intruder := client.ActingAs(&other)
	intruder.Get(client.Route("whatsapp-chats.index", "number", first.ID)).AssertNotFound()
	intruder.Get(client.Route("whatsapp-chats.show", "number", first.ID, "chat", firstChat.ID)).AssertNotFound()
	intruder.Get(client.Route("whatsapp-chats.show", "number", stranger.ID, "chat", firstChat.ID)).AssertNotFound()
	intruder.GetJSON("/whatsapp/chats/" + itoa(stranger.ID) + "/" + itoa(firstChat.ID) + "/messages").AssertNotFound()
	intruder.Get(client.Route("whatsapp-numbers.show", "number", first.ID)).AssertNotFound()
}

func TestReceiptsOnlyMoveMessagesForward(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	_, other := linkedNumber(client, &user)
	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", &number))
	otherChat := client.Create(factories.WhatsappChat.For("whatsapp_number", &other))
	sent := client.Create(factories.WhatsappMessage.For("whatsapp_number", &number).For("whatsapp_chat", &chat), func(m *models.WhatsappMessage) {
		m.MessageID = new("WA-OUT")
	})
	twin := client.Create(factories.WhatsappMessage.For("whatsapp_number", &other).For("whatsapp_chat", &otherChat), func(m *models.WhatsappMessage) {
		m.MessageID = new("WA-OUT")
	})

	receipt := func(status string) map[string]any {
		return event("receipt", "evt-"+status, number.SessionID, client.Now(), map[string]any{
			"chat": chat.ChatJID, "sender": chat.ChatJID, "message_ids": []string{"WA-OUT"}, "status": status,
			"from_me": false, "timestamp": client.Now(),
		})
	}

	postWebhook(t, client, receipt("delivered")).AssertOK()
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"id": sent.ID, "status": "delivered"})
	postWebhook(t, client, receipt("read")).AssertOK()
	// Wasla doesn't promise an order, so a late "delivered" mustn't take the message back...
	late := receipt("delivered")
	late["id"] = "evt-delivered-late"
	postWebhook(t, client, late).AssertOK()

	client.AssertDatabaseHas("whatsapp_messages", db.Values{"id": sent.ID, "status": "read"})
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"id": twin.ID, "status": "sent"})
}

func TestTheOwnerReadingAChatOnThePhoneClearsItsUnreadCount(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", &number), func(c *models.WhatsappChat) { c.UnreadCount = 4 })

	postWebhook(t, client, event("receipt", "evt-read-self", number.SessionID, client.Now(), map[string]any{
		"chat": chat.ChatJID, "message_ids": []string{"WA-IN"}, "status": "read_self", "from_me": true, "timestamp": client.Now(),
	})).AssertOK()

	client.AssertDatabaseHas("whatsapp_chats", db.Values{"id": chat.ID, "unread_count": 0})
}

func TestHistorySyncKeepsChatsAndMessagesOnce(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	earlier := client.Now().Add(-48 * time.Hour)
	batch := func(id string) map[string]any {
		return event("history.sync", id, number.SessionID, client.Now(), map[string]any{
			"sync_type": "INITIAL_BOOTSTRAP", "chunk_order": 1, "progress": 40, "batch": 1, "batches": 1,
			"conversations": []any{
				map[string]any{
					"chat": "212600000001@s.whatsapp.net", "name": "Salim Blal", "unread_count": 3,
					"messages": []any{
						map[string]any{"id": "H-1", "chat": "212600000001@s.whatsapp.net", "sender": "212600000001@s.whatsapp.net",
							"kind": "text", "text": "Old question", "timestamp": earlier, "history": true},
						map[string]any{"id": "H-2", "chat": "212600000001@s.whatsapp.net", "from_me": true, "kind": "text",
							"text": "Old answer", "timestamp": earlier.Add(time.Minute), "history": true},
					},
				},
				map[string]any{
					"chat": "120363000000000000@g.us", "name": "Nexudev team",
					"messages": []any{
						map[string]any{"id": "H-3", "chat": "120363000000000000@g.us", "sender": "212611111111@s.whatsapp.net",
							"push_name": "Youssef", "is_group": true, "kind": "image", "text": "", "timestamp": earlier,
							"media": map[string]any{"mimetype": "image/jpeg", "size": 48213}, "history": true},
					},
				},
				// Conversations may come with no messages, only what WhatsApp knows of the chat.
				map[string]any{"chat": "212622222222@s.whatsapp.net", "name": "Karim"},
			},
		})
	}

	postWebhook(t, client, batch("evt-history-1")).AssertOK()
	// A message can come again in a later chunk, under another event...
	postWebhook(t, client, batch("evt-history-2")).AssertOK()

	client.AssertDatabaseCount("whatsapp_messages", 3)
	client.AssertDatabaseCount("whatsapp_chats", 3)
	client.AssertDatabaseHas("whatsapp_chats", db.Values{
		"chat_jid": "212600000001@s.whatsapp.net", "name": "Salim Blal", "unread_count": 3, "last_message_preview": "Old answer",
	})
	client.AssertDatabaseHas("whatsapp_chats", db.Values{
		"chat_jid": "120363000000000000@g.us", "name": "Nexudev team", "is_group": true, "last_message_preview": "📷 Photo", "unread_count": 0,
	})
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "H-2", "direction": "out", "status": "sent"})
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "H-3", "kind": "image", "sender_name": "Youssef"})
}

func TestReactionsEditsAndDeletesChangeTheirMessage(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	_, other := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	postWebhook(t, client, incoming(number.SessionID, "WA-1", chat, "Bghit 2 dyal l bottes", client.Now())).AssertOK()
	postWebhook(t, client, incoming(other.SessionID, "WA-1", chat, "Same ID, another number", client.Now())).AssertOK()

	change := func(id, kind, text string) map[string]any {
		e := incoming(number.SessionID, id, chat, text, client.Now())
		e["data"].(map[string]any)["kind"] = kind
		e["data"].(map[string]any)["target_id"] = "WA-1"
		return e
	}

	postWebhook(t, client, change("WA-2", "reaction", "👍")).AssertOK()
	postWebhook(t, client, change("WA-3", "edit", "Bghit 3 dyal l bottes")).AssertOK()

	edited := messagesOf(t, client, number)[0]
	if edited.Body != "Bghit 3 dyal l bottes" || edited.EditedAt == nil || edited.Reactions == nil ||
		edited.Reactions.V["212600000001@s.whatsapp.net"] != "👍" {
		t.Fatalf("the message wasn't edited and reacted to: %+v", edited)
	}

	postWebhook(t, client, change("WA-4", "reaction", "")).AssertOK()
	postWebhook(t, client, change("WA-5", "revoke", "")).AssertOK()

	deleted := messagesOf(t, client, number)
	if len(deleted) != 1 || deleted[0].Body != "" || deleted[0].DeletedAt == nil || len(deleted[0].Reactions.V) != 0 {
		t.Fatalf("the message wasn't deleted: %d %q %v %v", len(deleted), deleted[0].Body, deleted[0].DeletedAt, deleted[0].Reactions)
	}
	if untouched := messagesOf(t, client, other)[0]; untouched.Body != "Same ID, another number" || untouched.DeletedAt != nil {
		t.Fatalf("another number's message changed: %+v", untouched)
	}
}

// changeTo is a reaction, an edit or a delete of a number, about the message target, that happened at a time.
func changeTo(session, id, chat, kind, target, text string, at time.Time) map[string]any {
	e := event("message", "evt-"+id, session, at, map[string]any{
		"id": id, "chat": chat, "sender": chat, "kind": kind, "target_id": target, "text": text, "timestamp": at,
	})

	return e
}

func TestAReactionThatArrivesBeforeItsMessageShowsOnceItArrives(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	now := client.Now()

	postWebhook(t, client, changeTo(number.SessionID, "R-1", chat, "reaction", "WA-1", "❤️", now)).AssertOK()
	// A newer reaction of the same person, then an older one delivered late...
	postWebhook(t, client, changeTo(number.SessionID, "R-2", chat, "reaction", "WA-1", "👍", now.Add(2*time.Second))).AssertOK()
	postWebhook(t, client, changeTo(number.SessionID, "R-3", chat, "reaction", "WA-1", "😂", now.Add(time.Second))).AssertOK()
	client.AssertDatabaseCount("whatsapp_pending_changes", 1)
	client.AssertDatabaseCount("whatsapp_messages", 0)

	postWebhook(t, client, incoming(number.SessionID, "WA-1", chat, "Salam", now.Add(-time.Minute))).AssertOK()

	message := messagesOf(t, client, number)[0]
	if message.Reactions == nil || len(message.Reactions.V) != 1 || message.Reactions.V[chat] != "👍" {
		t.Fatalf("the reaction that waited wasn't applied: %+v", message.Reactions)
	}
	client.AssertDatabaseCount("whatsapp_pending_changes", 0)
}

func TestAnEditThatArrivesBeforeItsMessageIsApplied(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	now := client.Now()

	postWebhook(t, client, changeTo(number.SessionID, "E-1", chat, "edit", "WA-1", "Bghit 3 dyal l bottes", now.Add(time.Minute))).AssertOK()
	postWebhook(t, client, changeTo(number.SessionID, "E-2", chat, "edit", "WA-1", "Bghit 2 dyal l bottes", now)).AssertOK()
	client.AssertDatabaseCount("whatsapp_pending_changes", 1)

	batch := event("history.sync", "evt-history", number.SessionID, now, map[string]any{
		"conversations": []any{map[string]any{
			"chat": chat, "messages": []any{map[string]any{
				"id": "WA-1", "chat": chat, "sender": chat, "kind": "text", "text": "Bghit 1 dyal l bottes",
				"timestamp": now.Add(-time.Hour), "history": true,
			}},
		}},
	})
	postWebhook(t, client, batch).AssertOK()

	message := messagesOf(t, client, number)[0]
	if message.Body != "Bghit 3 dyal l bottes" || message.EditedAt == nil {
		t.Fatalf("the latest edit that waited wasn't applied: %q %v", message.Body, message.EditedAt)
	}
	client.AssertDatabaseCount("whatsapp_pending_changes", 0)
}

func TestADeleteThatArrivesBeforeItsMessageMarksItDeleted(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	now := client.Now()

	// An edit that happened after the delete doesn't bring the message back.
	postWebhook(t, client, changeTo(number.SessionID, "D-1", chat, "revoke", "WA-1", "", now)).AssertOK()
	postWebhook(t, client, changeTo(number.SessionID, "E-1", chat, "edit", "WA-1", "Edited after the delete", now.Add(time.Minute))).AssertOK()
	client.AssertDatabaseCount("whatsapp_pending_changes", 2)

	postWebhook(t, client, incoming(number.SessionID, "WA-1", chat, "Salam", now.Add(-time.Minute))).AssertOK()

	message := messagesOf(t, client, number)[0]
	if message.Body != "" || message.DeletedAt == nil {
		t.Fatalf("the message isn't marked deleted: %q %v", message.Body, message.DeletedAt)
	}
	client.AssertDatabaseCount("whatsapp_pending_changes", 0)
}

func TestAPendingChangeNeverAppliesToAnotherNumbersMessage(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	_, other := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	now := client.Now()

	postWebhook(t, client, changeTo(number.SessionID, "R-1", chat, "reaction", "WA-1", "❤️", now)).AssertOK()
	postWebhook(t, client, changeTo(number.SessionID, "D-1", chat, "revoke", "WA-1", "", now)).AssertOK()

	postWebhook(t, client, incoming(other.SessionID, "WA-1", chat, "Same ID, another number", now)).AssertOK()

	twin := messagesOf(t, client, other)[0]
	if twin.DeletedAt != nil || twin.Reactions != nil || twin.Body != "Same ID, another number" {
		t.Fatalf("another number's message changed: %+v", twin)
	}
	client.AssertDatabaseCount("whatsapp_pending_changes", 2)

	postWebhook(t, client, incoming(number.SessionID, "WA-1", chat, "Salam", now)).AssertOK()
	own := messagesOf(t, client, number)[0]
	if own.DeletedAt == nil || own.Reactions == nil || own.Reactions.V[chat] != "❤️" {
		t.Fatalf("the changes that waited for the number's own message weren't applied: %+v", own)
	}
	client.AssertDatabaseCount("whatsapp_pending_changes", 0)
}

func TestPendingChangesThatWaitTooLongAreForgotten(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"

	postWebhook(t, client, changeTo(number.SessionID, "R-1", chat, "reaction", "WA-OLD", "❤️", client.Now())).AssertOK()
	client.Travel(8 * 24 * time.Hour)
	postWebhook(t, client, changeTo(number.SessionID, "R-2", chat, "reaction", "WA-NEW", "👍", client.Now())).AssertOK()
	client.AssertDatabaseCount("whatsapp_pending_changes", 1)

	postWebhook(t, client, incoming(number.SessionID, "WA-OLD", chat, "Salam", client.Now())).AssertOK()
	if message := messagesOf(t, client, number)[0]; message.Reactions != nil {
		t.Fatalf("a reaction older than a week was applied: %+v", message.Reactions)
	}
}

func TestSessionStatusShowsTheQRCodeThenTheLinkedNumber(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	start := client.Now()

	postWebhook(t, client, event("session.status", "evt-qr", number.SessionID, start, map[string]any{
		"status": "qr", "qr": "https://wa.me/settings/linked_devices#2@abc,def,ghi",
	})).AssertOK()

	pairing, _ := model.Find[models.WhatsappNumber](client.Context(), number.ID)
	if pairing.Status != models.NumberPairing || *pairing.QR != "https://wa.me/settings/linked_devices#2@abc,def,ghi" || pairing.QRImage == nil {
		t.Fatalf("the number doesn't show its QR code: %+v", pairing)
	}

	postWebhook(t, client, event("session.status", "evt-connected", number.SessionID, start.Add(2*time.Second), map[string]any{
		"status": "connected", "jid": "212700000000@s.whatsapp.net", "phone": "212700000000", "push_name": "Nexudev",
	})).AssertOK()
	// An older status that Wasla retried late mustn't overwrite the newer one...
	postWebhook(t, client, event("session.status", "evt-connecting", number.SessionID, start.Add(time.Second), map[string]any{
		"status": "connecting",
	})).AssertOK()

	linked, _ := model.Find[models.WhatsappNumber](client.Context(), number.ID)
	if linked.Status != models.NumberConnected || *linked.Phone != "212700000000" || *linked.DisplayName != "Nexudev" ||
		linked.QR != nil || linked.QRImage != nil || linked.LastSeenAt == nil {
		t.Fatalf("the number isn't shown as linked: %+v", linked)
	}

	postWebhook(t, client, event("session.status", "evt-unknown", "floki-deleted", client.Now(), map[string]any{
		"status": "connected",
	})).AssertOK()
}

func TestSentAndFailedEventsTellWhatCameOfAMessage(t *testing.T) {
	client := whatsappApp(t)
	wasla := queuingWasla(client)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", &number))
	path := "/whatsapp/chats/" + itoa(number.ID) + "/" + itoa(chat.ID)

	browser := client.ActingAs(&user)
	browser.Post(path+"/messages", formValues("text", "Ghadi nsiftlik l'facture")).AssertRedirect(path)
	browser.Post(path+"/messages", formValues("text", "Second one")).AssertRedirect(path)
	wasla.AssertSentCount(2)

	messages := messagesOf(t, client, number)
	first, second := messages[0], messages[1]
	if first.Status != models.MessageQueued || first.Ref == nil || first.WaslaID == nil || first.MessageID != nil {
		t.Fatalf("the message isn't queued: %+v", first)
	}

	postWebhook(t, client, event("message.sent", "evt-sent", number.SessionID, client.Now(), map[string]any{
		"id": *first.WaslaID, "session": number.SessionID, "reference": *first.Ref, "to": chat.ChatJID, "chat": chat.ChatJID,
		"status": "sent", "wa_message_id": "WA-SENT", "sent_at": client.Now(),
	})).AssertOK()
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"id": first.ID, "message_id": "WA-SENT", "status": "sent"})

	// Wasla may only know its own ID of a message...
	postWebhook(t, client, event("message.failed", "evt-failed", number.SessionID, client.Now(), map[string]any{
		"id": *second.WaslaID, "session": number.SessionID, "status": "failed", "error": "not on WhatsApp",
	})).AssertOK()
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"id": second.ID, "status": "failed", "error": "not on WhatsApp"})

	// The owner's phone may tell about a message too, which mustn't show it twice.
	echo := incoming(number.SessionID, "WA-SENT", chat.ChatJID, "Ghadi nsiftlik l'facture", client.Now())
	echo["data"].(map[string]any)["from_me"] = true
	postWebhook(t, client, echo).AssertOK()
	client.AssertDatabaseCount("whatsapp_messages", 2)
}
