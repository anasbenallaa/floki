package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/wasla"
)

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func formValues(pairs ...string) url.Values {
	values := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		values.Set(pairs[i], pairs[i+1])
	}

	return values
}

// apiKeyFor gives a client an API key, and returns the key.
func apiKeyFor(t *testing.T, client *laraveltest.Client, owner *models.WhatsappClient) string {
	t.Helper()

	plain, prefix, hash := actions.NewAPIKey()
	key := models.WhatsappAPIKey{Name: "Shop", Prefix: prefix, Hash: hash}
	if err := model.CreateRelated(client.Context(), owner, "api_keys", &key); err != nil {
		t.Fatal(err)
	}

	return plain
}

// isSignedByFloki checks a request to Wasla like Wasla does.
func isSignedByFloki(req *httpclienttest.Request, now time.Time) bool {
	return wasla.Verify(waslaSecret, req.Header, req.Method, strings.TrimPrefix(req.URL, waslaURL), req.Body, now) == nil
}

func queuingWasla(client *laraveltest.Client) *httpclienttest.Fake {
	queued := 0
	return httpclienttest.New(client).
		Respond(waslaURL+"/api/v1/sessions/*/messages", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			sent, _ := req.JSON[map[string]any]()
			queued++
			return httpclienttest.JSON(map[string]any{"data": map[string]any{
				"id": "wasla-" + strconv.Itoa(queued), "reference": sent["reference"], "to": sent["to"], "text": sent["text"],
				"status": "queued", "wa_message_id": nil,
			}}).WithStatus(http.StatusAccepted)
		})).
		PreventStrayRequests()
}

func TestClientsSendMessagesThroughFlokiWithTheirAPIKey(t *testing.T) {
	client := whatsappApp(t)
	fake := queuingWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)

	client.WithToken(key).
		PostJSON("/api/whatsapp/messages", map[string]any{"number": number.SessionID, "to": "+212 600-000001", "text": "Your order shipped"}).
		AssertAccepted().
		AssertJSONPath("data.status", "queued").
		AssertJSONPath("data.to", "212600000001@s.whatsapp.net")

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		sent, _ := req.JSON[map[string]any]()
		return req.Method == http.MethodPost && req.URL == waslaURL+"/api/v1/sessions/"+number.SessionID+"/messages" &&
			isSignedByFloki(req, client.Now()) && sent["to"] == "212600000001@s.whatsapp.net" && sent["text"] == "Your order shipped" &&
			strings.HasPrefix(sent["reference"].(string), "flk-")
	})
	client.AssertDatabaseHas("whatsapp_messages", db.Values{
		"whatsapp_number_id": number.ID, "whatsapp_client_id": owner.ID, "direction": "out", "status": "queued", "body": "Your order shipped",
	})
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"whatsapp_number_id": number.ID, "chat_jid": "212600000001@s.whatsapp.net"})

	// A client with one number may leave it out, and the phone of the number names it too...
	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "Second"}).AssertAccepted()
	client.WithHeader("X-Api-Key", key).
		PostJSON("/api/whatsapp/messages", map[string]any{"number": "+" + *number.Phone, "to": "212600000001", "text": "Third"}).
		AssertAccepted()
	fake.AssertSentCount(3)
}

func TestAPIKeysOnlySendFromTheNumbersOfTheirClient(t *testing.T) {
	client := whatsappApp(t)
	fake := queuingWasla(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	shop, shopNumber := linkedNumber(client, &user)
	_, agencyNumber := linkedNumber(client, &user)
	_, strangerNumber := linkedNumber(client, &other)
	key := apiKeyFor(t, client, &shop)

	send := func(number, text string) *httpclienttest.Fake {
		client.WithToken(key).
			PostJSON("/api/whatsapp/messages", map[string]any{"number": number, "to": "212600000001", "text": text}).
			AssertNotFound()
		return fake
	}
	send(agencyNumber.SessionID, "From another client's number")
	send(strangerNumber.SessionID, "From another user's number")
	send(*agencyNumber.Phone, "By the phone of another client's number")

	client.PostJSON("/api/whatsapp/messages", map[string]any{"number": shopNumber.SessionID, "to": "212600000001", "text": "x"}).
		AssertUnauthorized()
	client.WithToken("flk_not-a-key").
		PostJSON("/api/whatsapp/messages", map[string]any{"number": shopNumber.SessionID, "to": "212600000001", "text": "x"}).
		AssertUnauthorized()
	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"number": shopNumber.SessionID, "to": "hello", "text": "x"}).
		AssertUnprocessable()

	fake.AssertNothingSent()
	client.AssertDatabaseCount("whatsapp_messages", 0)

	if err := model.Update(client.Context(), &shopNumber, db.Values{"status": models.NumberLoggedOut}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "x"}).AssertConflict()
}

func TestRepliesQuoteAMessageOfTheSameChat(t *testing.T) {
	client := whatsappApp(t)
	fake := queuingWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", &number), func(c *models.WhatsappChat) {
		c.ChatJID = "212600000001@s.whatsapp.net"
	})
	elsewhere := client.Create(factories.WhatsappChat.For("whatsapp_number", &number))
	question := client.Create(factories.WhatsappMessage.For("whatsapp_number", &number).For("whatsapp_chat", &chat), func(m *models.WhatsappMessage) {
		m.MessageID, m.Direction, m.Body, m.SenderJID = new("WA-Q"), models.MessageIn, "Fin wslat l'commande?", new("212600000001@s.whatsapp.net")
	})
	client.Create(factories.WhatsappMessage.For("whatsapp_number", &number).For("whatsapp_chat", &elsewhere), func(m *models.WhatsappMessage) {
		m.MessageID = new("WA-ELSEWHERE")
	})

	client.WithToken(key).
		PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "Ghadi twslek ghda", "reply_to": "WA-Q"}).
		AssertAccepted().
		AssertJSONPath("data.reply_to", "WA-Q")
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		sent, _ := req.JSON[map[string]any]()
		reply, _ := sent["reply_to"].(map[string]any)
		return reply["id"] == "WA-Q" && reply["sender"] == *question.SenderJID && reply["text"] == question.Body && sent["to"] == chat.ChatJID
	})
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"quoted_message_id": "WA-Q", "quoted_preview": "Fin wslat l'commande?"})

	client.WithToken(key).
		PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "x", "reply_to": "WA-ELSEWHERE"}).
		AssertUnprocessable()
	client.ActingAs(&user).
		Post("/whatsapp/chats/"+itoa(number.ID)+"/"+itoa(chat.ID)+"/messages", formValues("text", "x", "reply_to", "WA-ELSEWHERE")).
		AssertInvalid("reply_to")
	fake.AssertSentCount(1)
}

func TestMessagesThatWaslaRefusesAreKeptAsFailed(t *testing.T) {
	client := whatsappApp(t)
	httpclienttest.New(client).
		Respond(waslaURL+"/api/v1/sessions/*/messages", httpclienttest.JSON(map[string]any{"message": "Session not linked."}).WithStatus(http.StatusConflict)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)

	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "x"}).
		AssertStatus(http.StatusBadGateway).
		AssertJSONPath("data.status", "failed").
		AssertJSONPath("data.error", "This number isn't linked to WhatsApp. Scan its QR code again.")
}

func TestAPIKeysAreShownOnceAndKeptAsAHash(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	foreign, _ := linkedNumber(client, &other)
	browser := client.ActingAs(&user)

	browser.Post("/whatsapp/api-keys", formValues("client_id", itoa(owner.ID), "name", "Shopify app")).
		AssertRedirect("/whatsapp/api-keys")
	browser.Post("/whatsapp/api-keys", formValues("client_id", itoa(foreign.ID), "name", "Sneaky")).
		AssertInvalid("client_id")

	key, err := model.Query[models.WhatsappAPIKey]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if key.WhatsappClientID != owner.ID || !strings.HasPrefix(key.Prefix, "flk_") || len(key.Hash) != 64 {
		t.Fatalf("the key wasn't kept as a hash: %+v", key)
	}

	browser.Get("/whatsapp/api-keys").
		AssertInertia("whatsapp/ApiKeys").
		AssertProp("apiKeys.0.prefix", key.Prefix).
		AssertProp("apiKeys.0.client_name", owner.Name).
		AssertDontSee(key.Hash)

	client.ActingAs(&other).Delete("/whatsapp/api-keys/" + itoa(key.ID)).AssertNotFound()
	browser.Delete("/whatsapp/api-keys/" + itoa(key.ID)).AssertRedirect("/whatsapp/api-keys")
	client.AssertDatabaseCount("whatsapp_api_keys", 0)
}

func TestNumbersAreLinkedByScanningAQRCode(t *testing.T) {
	client := whatsappApp(t)
	polls := 0
	fake := httpclienttest.New(client).
		Respond(waslaURL+"/api/v1/sessions/*/pairing", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.Method == http.MethodPost {
				return httpclienttest.JSON(map[string]any{"data": map[string]any{"status": "qr", "qr": "2@first-qr"}})
			}
			polls++
			if polls == 1 {
				return httpclienttest.JSON(map[string]any{"data": map[string]any{
					"status": "qr", "qr": "2@second-qr", "qr_image": "data:image/png;base64,c2Vjb25k",
				}})
			}
			return httpclienttest.JSON(map[string]any{"data": map[string]any{
				"status": "connected", "jid": "212700000000@s.whatsapp.net", "phone": "212700000000", "push_name": "Nexudev",
			}})
		})).
		Respond(waslaURL+"/api/v1/sessions", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			created, _ := req.JSON[map[string]any]()
			return httpclienttest.JSON(map[string]any{"data": map[string]any{"id": created["id"], "status": "new"}}).WithStatus(http.StatusCreated)
		})).
		PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Post("/whatsapp/clients", formValues("name", "Simac Shoes")).AssertRedirect("/whatsapp/clients")
	owner, err := model.Query[models.WhatsappClient]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser.WithoutRedirects().Post("/whatsapp/clients/"+itoa(owner.ID)+"/numbers", formValues("name", "Support")).AssertRedirectContains("/whatsapp/numbers/")
	number, err := model.Query[models.WhatsappNumber]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if number.UserID != user.ID || number.Status != models.NumberPairing || *number.QR != "2@first-qr" {
		t.Fatalf("the number isn't waiting to be scanned: %+v", number)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		created, _ := req.JSON[map[string]any]()
		return req.Method == http.MethodPost && req.URL == waslaURL+"/api/v1/sessions" && created["id"] == number.SessionID &&
			isSignedByFloki(req, client.Now())
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.URL == waslaURL+"/api/v1/sessions/"+number.SessionID+"/pairing" &&
			string(req.Body) == "{}" && isSignedByFloki(req, client.Now())
	})

	path := client.Route("whatsapp-numbers.show", "number", number.ID)
	browser.Get(path).
		AssertInertia("whatsapp/Number").
		AssertProp("number.status", "pairing").
		AssertProp("number.qr_image", "data:image/png;base64,c2Vjb25k").
		AssertProp("number.client_name", "Simac Shoes").
		AssertHeaderContains("Cache-Control", "no-store")
	browser.Get(path).
		AssertProp("number.status", "connected").
		AssertProp("number.phone", "212700000000").
		AssertProp("number.qr_image", nil)
}

func TestNumbersCanBeLinkedWithAPairingCode(t *testing.T) {
	client := whatsappApp(t)
	fake := httpclienttest.New(client).
		Respond(waslaURL+"/api/v1/sessions/*/pairing", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.JSON(map[string]any{"data": map[string]any{"status": "qr", "qr": "2@qr", "pair_code": "ABCD-EFGH"}})
		})).
		Respond(waslaURL+"/api/v1/sessions", httpclienttest.JSON(map[string]any{"data": map[string]any{"status": "qr"}})).
		PreventStrayRequests()
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	browser := client.ActingAs(&user).WithoutRedirects()
	path := "/whatsapp/numbers/" + itoa(number.ID)

	browser.Post(path+"/pairing", formValues("phone", "+212 700-000000")).AssertRedirect(path)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		sent, _ := req.JSON[map[string]any]()
		return req.Method == http.MethodPost && strings.HasSuffix(req.URL, "/pairing") && sent["phone"] == "212700000000"
	})
	client.AssertDatabaseHas("whatsapp_numbers", db.Values{"id": number.ID, "status": "pairing", "pair_code": "ABCD-EFGH"})

	browser.Post(path+"/pairing", formValues("phone", "not a phone")).AssertInvalid("phone")
}

func TestNumbersAreUnlinkedBeforeTheyAreDeleted(t *testing.T) {
	client := whatsappApp(t)
	fake := httpclienttest.New(client).
		Respond(waslaURL+"/api/v1/sessions/*", httpclienttest.Status(http.StatusNoContent)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", &number))
	client.Create(factories.WhatsappMessage.For("whatsapp_number", &number).For("whatsapp_chat", &chat))

	client.ActingAs(&other).Delete("/whatsapp/numbers/" + itoa(number.ID)).AssertNotFound()
	client.ActingAs(&user).Delete("/whatsapp/clients/" + itoa(owner.ID)).AssertRedirect("/whatsapp/clients")
	client.AssertModelExists(&owner)

	client.ActingAs(&user).Delete("/whatsapp/numbers/" + itoa(number.ID)).AssertRedirect("/whatsapp/clients")
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodDelete && req.URL == waslaURL+"/api/v1/sessions/"+number.SessionID && isSignedByFloki(req, client.Now())
	})
	client.AssertDatabaseCount("whatsapp_numbers", 0)
	client.AssertDatabaseCount("whatsapp_messages", 0)

	client.ActingAs(&user).Delete("/whatsapp/clients/" + itoa(owner.ID)).AssertRedirect("/whatsapp/clients")
	client.AssertModelMissing(&owner)
}

func TestOpeningAChatReadsItAndLoadsOlderMessagesOnScroll(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", &number), func(c *models.WhatsappChat) {
		c.UnreadCount = 4
	})
	start := client.Now().Add(-time.Hour)
	for i := range 45 {
		client.Create(factories.WhatsappMessage.For("whatsapp_number", &number).For("whatsapp_chat", &chat), func(m *models.WhatsappMessage) {
			m.Body = "Message " + strconv.Itoa(i)
			m.SentAt = start.Add(time.Duration(i) * time.Minute)
		})
	}
	browser := client.ActingAs(&user)

	browser.Get(client.Route("whatsapp-chats.show", "number", number.ID, "chat", chat.ID)).
		AssertInertia("whatsapp/Chats").
		AssertProp("chat.id", chat.ID).
		AssertProp("chats.0.unread_count", 0).
		AssertProp("messages.data.0.body", "Message 44").
		AssertProp("messages.data.39.body", "Message 5").
		AssertPropMissing("messages.data.40")
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"id": chat.ID, "unread_count": 0})

	messages := "/whatsapp/chats/" + itoa(number.ID) + "/" + itoa(chat.ID) + "/messages"
	var cursor string
	browser.GetJSON(messages).
		AssertOK().
		AssertJSONCount("data", 40).
		AssertJSONPathWhere("next_cursor", func(next string) bool { cursor = next; return next != "" })
	browser.GetJSON(messages+"?cursor="+url.QueryEscape(cursor)).
		AssertJSONCount("data", 5).
		AssertJSONPath("data.4.body", "Message 0").
		AssertJSONPath("next_cursor", nil)

	browser.Get("/whatsapp/chats").AssertRedirect("/whatsapp/chats/" + itoa(number.ID))
	browser.Get("/whatsapp/clients").AssertInertia("whatsapp/Clients").AssertProp("clients.0.numbers.0.id", number.ID)
}
