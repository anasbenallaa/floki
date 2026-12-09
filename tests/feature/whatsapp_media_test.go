package feature_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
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
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/wasla"
)

// slowWasla is Wasla with media: it records what Floki asks of it and answers like Wasla's docs/API.md says.
type slowWasla struct {
	fake   *httpclienttest.Fake
	sends  []map[string]any
	reads  []map[string]any
	reader []string
	// answer replaces the answer to a message that comes in, to make Wasla refuse it.
	answer *httpclienttest.Response
	// file is what a download streams, and fileAnswer replaces that answer.
	file       []byte
	fileAnswer *httpclienttest.Response
	readAnswer *httpclienttest.Response
	downloads  []string
	down       bool
}

func fakeWasla(client *laraveltest.Client) *slowWasla {
	w := &slowWasla{file: []byte("%PDF-1.4 fake")}
	w.fake = httpclienttest.New(client).
		Respond("*", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if w.down {
				return httpclienttest.FailedConnection()
			}

			switch {
			case req.Method == http.MethodPost && strings.HasSuffix(req.URL, "/messages"):
				sent, _ := req.JSON[map[string]any]()
				w.sends = append(w.sends, sent)
				if w.answer != nil {
					return *w.answer
				}

				return w.accepted(sent)
			case req.Method == http.MethodPost && strings.HasSuffix(req.URL, "/read"):
				sent, _ := req.JSON[map[string]any]()
				w.reads = append(w.reads, sent)
				w.reader = append(w.reader, req.URL)
				if w.readAnswer != nil {
					return *w.readAnswer
				}

				return httpclienttest.Status(http.StatusNoContent)
			case req.Method == http.MethodGet && strings.HasSuffix(req.URL, "/media"):
				w.downloads = append(w.downloads, req.URL)
				if w.fileAnswer != nil {
					return *w.fileAnswer
				}

				return httpclienttest.Text(string(w.file)).
					WithHeader("Content-Type", "application/pdf").
					WithHeader("Content-Disposition", `attachment; filename="devis.pdf"`)
			}

			return httpclienttest.Status(http.StatusNotFound)
		})).
		PreventStrayRequests()

	return w
}

// accepted is Wasla's 202 for a message, which for a file adds what it turned out to be.
func (w *slowWasla) accepted(sent map[string]any) httpclienttest.Answer {
	data := map[string]any{
		"id": "wasla-" + strconv.Itoa(len(w.sends)), "reference": sent["reference"], "to": sent["to"], "status": "queued",
		"type": "text", "text": sent["text"], "media": nil, "reason": nil,
	}
	if media, ok := sent["media"].(map[string]any); ok {
		encoded, _ := media["data"].(string)
		decoded, _ := base64.StdEncoding.DecodeString(encoded)
		sum := sha256.Sum256(decoded)
		data["type"], data["text"] = media["type"], nil
		data["mimetype"], data["size"], data["sha256"] = media["mimetype"], len(decoded), hex.EncodeToString(sum[:])
		data["media"] = map[string]any{"mimetype": media["mimetype"], "size": len(decoded), "file_name": media["file_name"], "caption": media["caption"]}
	}

	return httpclienttest.JSON(map[string]any{"data": data}).WithStatus(http.StatusAccepted)
}

func wasRefused(status int, code, message string) *httpclienttest.Response {
	answer := httpclienttest.JSON(map[string]any{"message": message, "error": code}).WithStatus(status)

	return &answer
}

func smallPNG(t *testing.T) []byte {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, 4, 4))
	picture.Set(1, 1, color.RGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, picture); err != nil {
		t.Fatal(err)
	}

	return buffer.Bytes()
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}

func TestAFileUploadedAsMultipartGoesToWaslaAsBase64(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	picture := smallPNG(t)

	client.WithToken(key).
		Upload("/api/whatsapp/messages",
			url.Values{"number": {number.SessionID}, "to": {"+212 600-000001"}, "caption": {"Hadi l facture"}},
			webtest.File{Field: "file", Name: "logo.png", Content: picture}).
		AssertAccepted().
		AssertJSONPath("data.status", "queued").
		AssertJSONPath("data.type", "image").
		AssertJSONPath("data.caption", "Hadi l facture").
		AssertJSONPath("data.media.mimetype", "image/png").
		AssertJSONPath("data.media.sha256", sha(picture)).
		AssertJSONPath("data.to", "212600000001@s.whatsapp.net")

	wa.fake.AssertSent(func(req *httpclienttest.Request) bool {
		sent, _ := req.JSON[map[string]any]()
		media, _ := sent["media"].(map[string]any)
		_, hasText := sent["text"]
		data, _ := base64.StdEncoding.DecodeString(media["data"].(string))

		return req.URL == waslaURL+"/api/v1/sessions/"+number.SessionID+"/messages" && isSignedByFloki(req, client.Now()) &&
			!hasText && sent["to"] == "212600000001@s.whatsapp.net" && strings.HasPrefix(sent["reference"].(string), "flk-") &&
			media["type"] == "image" && media["mimetype"] == "image/png" && media["caption"] == "Hadi l facture" &&
			media["sha256"] == sha(picture) && bytes.Equal(data, picture)
	})

	// The message keeps what the file is, but not the file...
	client.AssertDatabaseHas("whatsapp_messages", db.Values{
		"whatsapp_number_id": number.ID, "whatsapp_client_id": owner.ID, "direction": "out", "kind": "image",
		"body": "Hadi l facture", "status": "queued",
	})
	messages := messagesOf(t, client, number)
	if len(messages) != 1 || messages[0].Media == nil {
		t.Fatalf("messages = %+v", messages)
	}
	media := messages[0].Media.V
	if media.Mimetype != "image/png" || media.Size != int64(len(picture)) || media.SHA256 != sha(picture) || media.Downloadable {
		t.Fatalf("media = %+v", media)
	}
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"chat_jid": "212600000001@s.whatsapp.net", "last_message_preview": "📷 Photo · Hadi l facture"})
}

func TestADocumentOrVoiceNoteIsSentFromMultipartWithItsNameAndType(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)

	// A CSV is plain text to its bytes, and a document by its name...
	client.WithToken(key).
		Upload("/api/whatsapp/messages", url.Values{"to": {"212600000001"}}, webtest.File{Field: "file", Name: "stock.csv", Content: []byte("sku,qty\na,1\n")}).
		AssertAccepted().
		AssertJSONPath("data.type", "document").
		AssertJSONPath("data.media.file_name", "stock.csv").
		AssertJSONPath("data.media.mimetype", "text/csv")

	// ...and what the sender says about a file wins over what Floki guesses.
	ogg := append([]byte("OggS\x00\x02"), bytes.Repeat([]byte{0}, 64)...)
	client.WithToken(key).
		Upload("/api/whatsapp/messages",
			url.Values{"to": {"212600000001"}, "type": {"audio"}, "mimetype": {"audio/ogg"}, "ptt": {"true"}},
			webtest.File{Field: "file", Name: "note.ogg", Content: ogg}).
		AssertAccepted().
		AssertJSONPath("data.type", "audio")

	wa.fake.AssertSent(func(req *httpclienttest.Request) bool {
		sent, _ := req.JSON[map[string]any]()
		media, _ := sent["media"].(map[string]any)

		return media["type"] == "audio" && media["ptt"] == true && media["mimetype"] == "audio/ogg" && media["file_name"] == "note.ogg"
	})
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"last_message_preview": "🎤 Audio"})
}

func TestAFileSentAsJSONIsBase64DataOrAURLForWasla(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	pdf := []byte("%PDF-1.4 devis")
	send := func(media map[string]any) *webtest.Response {
		return client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "media": media})
	}

	// The type follows from the mimetype, and a data: prefix is fine.
	send(map[string]any{
		"data": "data:application/pdf;base64," + base64.StdEncoding.EncodeToString(pdf), "mimetype": "application/pdf",
		"file_name": "../devis 12.pdf", "caption": "Devis", "sha256": strings.ToUpper(sha(pdf)),
	}).
		AssertAccepted().
		AssertJSONPath("data.type", "document").
		AssertJSONPath("data.media.file_name", "devis 12.pdf").
		AssertJSONPath("data.media.size", len(pdf))

	// A URL isn't fetched by Floki: Wasla does, from the hosts it allows, and says what the file was...
	send(map[string]any{"type": "image", "url": "http://files.internal/logo.png", "mimetype": "image/png"}).
		AssertAccepted().
		AssertJSONPath("data.type", "image")

	wa.fake.AssertSent(func(req *httpclienttest.Request) bool {
		sent, _ := req.JSON[map[string]any]()
		media, _ := sent["media"].(map[string]any)
		_, hasData := media["data"]

		return media["type"] == "image" && media["url"] == "http://files.internal/logo.png" && !hasData
	})
	client.AssertDatabaseCount("whatsapp_messages", 2)
	_ = number
}

func TestFilesAreCheckedBeforeTheyGoToWasla(t *testing.T) {
	client := appWithSmallLimits(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	post := func(body map[string]any) *webtest.Response {
		body["to"] = "212600000001"

		return client.WithToken(key).PostJSON("/api/whatsapp/messages", body)
	}
	b64 := func(size int) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("a"), size)) }

	cases := []struct {
		name   string
		body   map[string]any
		status int
		code   string
		field  string
	}{
		{"too large for its type", map[string]any{"media": map[string]any{"type": "image", "data": b64(11), "mimetype": "image/jpeg"}}, 413, "media_too_large", "data"},
		{"too large as base64", map[string]any{"media": map[string]any{"type": "image", "data": b64(300), "mimetype": "image/jpeg"}}, 413, "media_too_large", "data"},
		{"webp isn't an image", map[string]any{"media": map[string]any{"type": "image", "data": b64(4), "mimetype": "image/webp"}}, 415, "unsupported_mimetype", "mimetype"},
		{"a voice note isn't mp3", map[string]any{"media": map[string]any{"type": "audio", "data": b64(4), "mimetype": "audio/mpeg", "ptt": true}}, 415, "unsupported_mimetype", "ptt"},
		{"ptt is for audio", map[string]any{"media": map[string]any{"type": "video", "data": b64(4), "mimetype": "video/mp4", "ptt": true}}, 422, "invalid_media", "ptt"},
		{"document needs a name", map[string]any{"media": map[string]any{"data": b64(4), "mimetype": "application/pdf"}}, 422, "invalid_media", "file_name"},
		{"no mimetype", map[string]any{"media": map[string]any{"type": "image", "data": b64(4)}}, 422, "invalid_media", "mimetype"},
		{"unknown type", map[string]any{"media": map[string]any{"type": "gif", "data": b64(4), "mimetype": "image/gif"}}, 422, "invalid_media", "type"},
		{"both data and url", map[string]any{"media": map[string]any{"type": "image", "data": b64(4), "url": "http://x.internal/a.png", "mimetype": "image/png"}}, 422, "invalid_media", "media"},
		{"neither data nor url", map[string]any{"media": map[string]any{"type": "image", "mimetype": "image/png"}}, 422, "invalid_media", "media"},
		{"bad base64", map[string]any{"media": map[string]any{"type": "image", "data": "!!!", "mimetype": "image/png"}}, 422, "invalid_media", "data"},
		{"wrong checksum", map[string]any{"media": map[string]any{"type": "image", "data": b64(4), "mimetype": "image/png", "sha256": strings.Repeat("0", 64)}}, 422, "invalid_media", "sha256"},
		{"a caption on audio", map[string]any{"media": map[string]any{"type": "audio", "data": b64(4), "mimetype": "audio/ogg", "caption": "x"}}, 422, "invalid_media", "caption"},
		{"url with credentials", map[string]any{"media": map[string]any{"type": "image", "url": "http://a:b@x.internal/a.png", "mimetype": "image/png"}}, 422, "invalid_media", "url"},
		{"text and a file", map[string]any{"text": "hi", "media": map[string]any{"type": "image", "data": b64(4), "mimetype": "image/png"}}, 422, "invalid_media", "text"},
	}
	for _, c := range cases {
		res := post(c.body)
		res.AssertStatus(c.status).AssertJSONPath("error", c.code)
		res.AssertJSONPathWhere("errors."+c.field, func(messages []any) bool { return len(messages) > 0 })
		if t.Failed() {
			t.Fatalf("%s: %s", c.name, res.Body)
		}
	}

	post(map[string]any{}).AssertUnprocessable()
	wa.fake.AssertNothingSent()
	client.AssertDatabaseCount("whatsapp_messages", 0)

	// Documents have the largest limit, and what's right goes through.
	post(map[string]any{"media": map[string]any{"data": b64(50), "mimetype": "application/pdf", "file_name": "a.pdf"}}).AssertAccepted()
}

func appWithSmallLimits(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"WASLA_URL": waslaURL, "WASLA_SECRET": waslaSecret, "WASLA_MAX_IMAGE_BYTES": "10", "WASLA_MAX_DOCUMENT_BYTES": "100",
	}))
}

func TestWaslasRefusalsOfAFileBecomeClearAPIErrors(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	send := func() *webtest.Response {
		return client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "212600000001", "media": map[string]any{"type": "image", "data": "aGk=", "mimetype": "image/png"},
		})
	}

	for _, c := range []struct {
		wasla  *httpclienttest.Response
		status int
		code   string
		reason string
	}{
		{wasRefused(409, "not_connected", "The number is offline."), 409, "not_connected", "linked but offline"},
		{wasRefused(409, "not_linked", "No."), 409, "not_linked", "isn't linked"},
		{wasRefused(413, "media_too_large", "The file is 20 MB, larger than the 16 MB limit for a image."), 413, "media_too_large", "16 MB"},
		{wasRefused(415, "unsupported_mimetype", "The file's content is image/gif, not the image/png declared."), 415, "unsupported_mimetype", "image/gif"},
		{wasRefused(422, "invalid_media", "The media.url host isn't allowed."), 422, "invalid_media", "isn't allowed"},
		{wasRefused(502, "upload_failed", "Uploading the file to WhatsApp failed: boom"), 502, "upload_failed", "boom"},
		{wasRefused(503, "gateway_unavailable", "x"), 503, "gateway_unavailable", "gateway"},
		{wasRefused(401, "", "Invalid signature."), 502, "wasla_unauthorized", "WASLA_SECRET"},
		{wasRefused(404, "", "Not found."), 502, "wasla_not_found", "Wasla"},
	} {
		wa.answer = c.wasla
		res := send().AssertStatus(c.status).AssertJSONPath("error", c.code).AssertJSONPath("data.status", "failed").
			AssertJSONPath("data.reason", c.code)
		if !strings.Contains(res.Body, c.reason) {
			t.Fatalf("%s: body %s lacks %q", c.code, res.Body, c.reason)
		}
	}
	client.AssertDatabaseCount("whatsapp_messages", 9)
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"whatsapp_number_id": number.ID, "status": "failed", "failure_reason": "upload_failed"})

	// A Wasla that can't be reached at all.
	wa.down = true
	send().AssertStatus(http.StatusBadGateway).AssertJSONPath("error", "wasla_unreachable")
}

func TestTextStillGoesToAWaslaWithoutMedia(t *testing.T) {
	client := whatsappApp(t)
	var bodies []map[string]any
	httpclienttest.New(client).
		Respond(waslaURL+"/api/v1/sessions/*/messages", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			sent, _ := req.JSON[map[string]any]()
			bodies = append(bodies, sent)
			// The older Wasla: no type, media or reason, and a refusal without a code...
			if sent["text"] == "refused" {
				return httpclienttest.JSON(map[string]any{"message": "Session not linked."}).WithStatus(http.StatusConflict)
			}

			return httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "old-1", "status": "queued", "text": sent["text"]}}).
				WithStatus(http.StatusAccepted)
		})).
		PreventStrayRequests()
	user := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)

	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "Salam"}).
		AssertAccepted().
		AssertJSONPath("data.type", "text").
		AssertJSONPath("data.text", "Salam").
		AssertJSONPath("data.media", nil).
		AssertJSONPath("data.status", "queued")
	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{"to": "212600000001", "text": "refused"}).
		AssertStatus(http.StatusBadGateway).
		AssertJSONPath("data.status", "failed").
		AssertJSONPath("data.error", "This number isn't linked to WhatsApp. Scan its QR code again.")

	if _, hasMedia := bodies[0]["media"]; hasMedia || bodies[0]["text"] != "Salam" || len(bodies[0]) != 3 {
		t.Fatalf("Wasla got %v for a text", bodies[0])
	}
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"kind": "text", "body": "Salam", "status": "queued", "wasla_id": "old-1"})
}

// inboundChat gives a number a chat with messages that came in, oldest first.
func inboundChat(t *testing.T, client *laraveltest.Client, number *models.WhatsappNumber, jid string, group bool, senders ...string) (models.WhatsappChat, []models.WhatsappMessage) {
	t.Helper()

	chat := client.Create(factories.WhatsappChat.For("whatsapp_number", number), func(c *models.WhatsappChat) {
		c.ChatJID, c.IsGroup, c.UnreadCount = jid, group, len(senders)
	})
	var messages []models.WhatsappMessage
	for i, sender := range senders {
		messages = append(messages, client.Create(factories.WhatsappMessage.For("whatsapp_number", number).For("whatsapp_chat", &chat), func(m *models.WhatsappMessage) {
			m.MessageID, m.Direction, m.Status, m.SenderJID = new("WA-"+strconv.Itoa(i+1)), models.MessageIn, models.MessageReceived, new(sender)
			m.SentAt = client.Now().Add(time.Duration(i) * time.Minute)
		}))
	}

	return chat, messages
}

func TestChatsAreMarkedReadOnWhatsApp(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	jid := "212600000001@s.whatsapp.net"
	chat, _ := inboundChat(t, client, &number, jid, false, jid, jid, jid)
	client.Create(factories.WhatsappMessage.For("whatsapp_number", &number).For("whatsapp_chat", &chat), func(m *models.WhatsappMessage) {
		m.MessageID = new("WA-OWN")
	})
	read := func(path string, body map[string]any) *webtest.Response {
		return client.WithToken(key).PostJSON(path, body)
	}

	// One message by ID, then everything that's left, and then nothing...
	read("/api/whatsapp/chats/"+jid+"/read", map[string]any{"message_ids": []string{"WA-2"}}).
		AssertOK().AssertJSONPath("data.marked", 1).AssertJSONPath("data.message_ids.0", "WA-2")
	read("/api/whatsapp/chats/212600000001/read", map[string]any{}).
		AssertOK().AssertJSONPath("data.marked", 2).AssertJSONPath("data.chat", jid)
	read("/api/whatsapp/chats/"+jid+"/read", nil).AssertOK().AssertJSONPath("data.marked", 0)

	if len(wa.reads) != 2 {
		t.Fatalf("Wasla was asked to mark %v", wa.reads)
	}
	if ids := wa.reads[1]["message_ids"].([]any); len(ids) != 2 {
		t.Fatalf("second call = %v", wa.reads[1])
	}
	if _, hasSender := wa.reads[0]["sender"]; hasSender || wa.reader[0] != waslaURL+"/api/v1/sessions/"+number.SessionID+"/chats/"+jid+"/read" {
		t.Fatalf("first call = %v at %s", wa.reads[0], wa.reader[0])
	}
	wa.fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/read") && isSignedByFloki(req, client.Now())
	})
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"id": chat.ID, "unread_count": 0})
	client.AssertDatabaseCount("whatsapp_messages", 4)
	if unread, _ := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_chat_id", chat.ID).WhereNull("read_at").Count(client.Context()); unread != 1 {
		t.Fatalf("%d messages still without read_at, want only the number's own", unread)
	}

	read("/api/whatsapp/chats/"+jid+"/read", map[string]any{"message_ids": []string{"WA-NOPE"}}).AssertUnprocessable()
	read("/api/whatsapp/chats/212699999999/read", map[string]any{}).AssertNotFound()
	read("/api/whatsapp/chats/nope/read", map[string]any{}).AssertUnprocessable()
	client.PostJSON("/api/whatsapp/chats/"+jid+"/read", map[string]any{}).AssertUnauthorized()
	if len(wa.reads) != 2 {
		t.Fatalf("a refused request reached Wasla: %v", wa.reads)
	}
}

func TestAGroupIsMarkedReadOneSenderAtATime(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	karim, salim := "212600000001@s.whatsapp.net", "212600000002@s.whatsapp.net"
	chat, _ := inboundChat(t, client, &number, "120363@g.us", true, karim, salim, karim)

	client.WithToken(key).PostJSON("/api/whatsapp/chats/120363@g.us/read", map[string]any{}).
		AssertOK().AssertJSONPath("data.marked", 3)

	bySender := map[string]int{}
	for _, read := range wa.reads {
		bySender[read["sender"].(string)] += len(read["message_ids"].([]any))
	}
	if len(wa.reads) != 2 || bySender[karim] != 2 || bySender[salim] != 1 {
		t.Fatalf("reads = %v", wa.reads)
	}
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"id": chat.ID, "unread_count": 0})
}

func TestMarkingReadSaysWhyWaslaRefused(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	jid := "212600000001@s.whatsapp.net"
	chat, _ := inboundChat(t, client, &number, jid, false, jid, jid)

	wa.readAnswer = wasRefused(409, "not_connected", "offline")
	client.WithToken(key).PostJSON("/api/whatsapp/chats/"+jid+"/read", map[string]any{}).
		AssertConflict().AssertJSONPath("error", "not_connected").AssertJSONPath("data.marked", 0)
	wa.readAnswer = wasRefused(502, "read_failed", "WhatsApp didn't take the read receipt")
	client.WithToken(key).PostJSON("/api/whatsapp/chats/"+jid+"/read", map[string]any{}).
		AssertStatus(http.StatusBadGateway).AssertJSONPath("error", "read_failed")

	// A refused read marks nothing, so it can be tried again...
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"id": chat.ID, "unread_count": 2})
	wa.readAnswer = nil
	client.WithToken(key).PostJSON("/api/whatsapp/chats/"+jid+"/read", map[string]any{}).AssertOK().AssertJSONPath("data.marked", 2)
}

func TestOnlyAClientsOwnNumbersAreMarkedRead(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	shop, _ := linkedNumber(client, &user)
	_, agency := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &shop)
	jid := "212600000001@s.whatsapp.net"
	inboundChat(t, client, &agency, jid, false, jid)

	client.WithToken(key).PostJSON("/api/whatsapp/chats/"+jid+"/read", map[string]any{"number": agency.SessionID}).AssertNotFound()
	client.WithToken(key).PostJSON("/api/whatsapp/chats/"+jid+"/read", map[string]any{}).AssertNotFound()
	if len(wa.reads) != 0 {
		t.Fatalf("Wasla was asked %v", wa.reads)
	}
}

func receivedFile(session, id, chat string, at time.Time, media map[string]any) map[string]any {
	return event("message", "evt-"+id, session, at, map[string]any{
		"id": id, "chat": chat, "chat_phone": "212600000001", "sender": chat, "sender_phone": "212600000001", "push_name": "Salim",
		"text": "Hada l devis", "kind": "document", "is_group": false, "from_me": false, "timestamp": at, "history": false, "media": media,
	})
}

func TestIncomingFilesKeepWhereWaslaStreamsThemFrom(t *testing.T) {
	client := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	chat := "212600000001@s.whatsapp.net"
	path := "/api/v1/sessions/" + number.SessionID + "/messages/WA-DOC/media"

	postWebhook(t, client, receivedFile(number.SessionID, "WA-DOC", chat, client.Now(), map[string]any{
		"mimetype": "application/pdf", "file_name": "devis.pdf", "size": 182344, "sha256": "4f1c", "downloadable": true, "download_path": path,
	})).AssertOK()
	// An older Wasla says only what the file is...
	postWebhook(t, client, receivedFile(number.SessionID, "WA-OLD", chat, client.Now(), map[string]any{
		"mimetype": "application/pdf", "file_name": "old.pdf", "size": 10,
	})).AssertOK()
	postWebhook(t, client, receivedFile(number.SessionID, "WA-NONE", chat, client.Now(), nil)).AssertOK()

	messages := messagesOf(t, client, number)
	if len(messages) != 3 {
		t.Fatalf("messages = %+v", messages)
	}
	doc := messages[0].Media.V
	if messages[0].Kind != "document" || messages[0].Body != "Hada l devis" || doc.Mimetype != "application/pdf" || doc.FileName != "devis.pdf" ||
		doc.Size != 182344 || doc.SHA256 != "4f1c" || !doc.Downloadable || doc.DownloadPath != path || !messages[0].IsDownloadable() {
		t.Fatalf("document = %+v %+v", messages[0], doc)
	}
	if old := messages[1].Media.V; old.Downloadable || old.FileName != "old.pdf" || messages[1].IsDownloadable() {
		t.Fatalf("older Wasla's file = %+v", old)
	}
	if messages[2].Media != nil {
		t.Fatalf("a text has media: %+v", messages[2].Media)
	}

	// A history sync that brings back a message from before Wasla kept the keys makes it downloadable...
	postWebhook(t, client, event("history.sync", "evt-h", number.SessionID, client.Now(), map[string]any{
		"sync_type": "RECENT", "batch": 1, "batches": 1,
		"conversations": []map[string]any{{"chat": chat, "messages": []map[string]any{{
			"id": "WA-OLD", "chat": chat, "sender": chat, "kind": "document", "text": "", "timestamp": client.Now(), "history": true,
			"media": map[string]any{"mimetype": "application/pdf", "file_name": "old.pdf", "downloadable": true, "download_path": "/api/v1/sessions/x/messages/WA-OLD/media"},
		}}}},
	})).AssertOK()
	if now := messagesOf(t, client, number)[1]; !now.IsDownloadable() || now.Media.V.FileName != "old.pdf" || now.Media.V.Size != 10 {
		t.Fatalf("after the history sync: %+v", now.Media)
	}
	client.AssertDatabaseCount("whatsapp_messages", 3)
}

func TestMediaOfIncomingMessagesStreamsFromWasla(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	chat := "212600000001@s.whatsapp.net"
	postWebhook(t, client, receivedFile(number.SessionID, "WA-DOC", chat, client.Now(), map[string]any{
		"mimetype": "application/pdf", "file_name": "devis.pdf", "downloadable": true,
	})).AssertOK()
	postWebhook(t, client, receivedFile(number.SessionID, "WA-OLD", chat, client.Now(), map[string]any{"mimetype": "application/pdf"})).AssertOK()
	stored := messagesOf(t, client, number)

	res := client.WithToken(key).Get("/api/whatsapp/messages/WA-DOC/media").AssertOK()
	if res.Body != string(wa.file) || res.Header.Get("Content-Type") != "application/pdf" ||
		!strings.Contains(res.Header.Get("Content-Disposition"), "devis.pdf") || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("download = %q %v", res.Body, res.Header)
	}
	wa.fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet && req.URL == waslaURL+"/api/v1/sessions/"+number.SessionID+"/messages/WA-DOC/media" &&
			isSignedByFloki(req, client.Now())
	})

	// Floki's own ID of the message does as well, and so does the other way to send the key...
	client.WithToken(key).Get("/api/whatsapp/messages/" + itoa(stored[0].ID) + "/media").AssertOK()
	client.WithHeader("X-Api-Key", key).Get("/api/whatsapp/messages/WA-DOC/media?number=" + number.SessionID).AssertOK()

	client.WithToken(key).Get("/api/whatsapp/messages/WA-OLD/media").AssertNotFound().AssertJSONPath("error", "media_not_found")
	client.WithToken(key).Get("/api/whatsapp/messages/WA-NOPE/media").AssertNotFound().AssertJSONPath("error", "message_not_found")
	client.Get("/api/whatsapp/messages/WA-DOC/media").AssertUnauthorized()
	if len(wa.downloads) != 3 {
		t.Fatalf("Wasla was asked for %v", wa.downloads)
	}
}

func TestMediaIsNotDownloadableFromAnotherClientOrOfWhatFlokiSent(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	shop, shopNumber := linkedNumber(client, &user)
	agency, agencyNumber := linkedNumber(client, &user)
	shopKey, agencyKey := apiKeyFor(t, client, &shop), apiKeyFor(t, client, &agency)
	chat := "212600000001@s.whatsapp.net"
	for _, number := range []models.WhatsappNumber{shopNumber, agencyNumber} {
		postWebhook(t, client, receivedFile(number.SessionID, "WA-SAME", chat, client.Now(), map[string]any{"mimetype": "application/pdf", "downloadable": true})).AssertOK()
	}
	postWebhook(t, client, receivedFile(shopNumber.SessionID, "WA-SHOP", chat, client.Now(), map[string]any{"mimetype": "application/pdf", "downloadable": true})).AssertOK()

	client.WithToken(agencyKey).Get("/api/whatsapp/messages/WA-SHOP/media").AssertNotFound()
	client.WithToken(shopKey).Get("/api/whatsapp/messages/WA-SHOP/media").AssertOK()
	// Each client sees its own copy of a message that's in two numbers...
	client.WithToken(agencyKey).Get("/api/whatsapp/messages/WA-SAME/media").AssertOK()

	// ...and a client with two numbers that both have it has to say which.
	second := client.Create(factories.WhatsappNumber.For("user", &user).For("whatsapp_client", &shop))
	postWebhook(t, client, receivedFile(second.SessionID, "WA-SAME", chat, client.Now(), map[string]any{"mimetype": "application/pdf", "downloadable": true})).AssertOK()
	client.WithToken(shopKey).Get("/api/whatsapp/messages/WA-SAME/media").AssertConflict().AssertJSONPath("error", "ambiguous_message")
	client.WithToken(shopKey).Get("/api/whatsapp/messages/WA-SAME/media?number=" + second.SessionID).AssertOK()

	// A file that Floki sent isn't kept anywhere that Wasla could stream it from.
	client.WithToken(shopKey).PostJSON("/api/whatsapp/messages", map[string]any{
		"number": shopNumber.SessionID, "to": "212600000009", "media": map[string]any{"type": "image", "data": "aGk=", "mimetype": "image/png"},
	}).AssertAccepted()
	sent, err := model.Query[models.WhatsappMessage]().WhereEq("kind", "image").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	downloads := len(wa.downloads)
	client.WithToken(shopKey).Get("/api/whatsapp/messages/"+itoa(sent.ID)+"/media").AssertNotFound().AssertJSONPath("error", "media_not_found")
	if len(wa.downloads) != downloads {
		t.Fatal("Floki asked Wasla for a file that it sent")
	}
}

func TestDownloadsSayWhyWaslaCouldNotStreamTheFile(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	postWebhook(t, client, receivedFile(number.SessionID, "WA-DOC", "212600000001@s.whatsapp.net", client.Now(), map[string]any{"mimetype": "application/pdf", "downloadable": true})).AssertOK()

	for _, c := range []struct {
		wasla  *httpclienttest.Response
		status int
		code   string
	}{
		{wasRefused(404, "media_not_found", "x"), 404, "media_not_found"},
		{wasRefused(410, "media_expired", "x"), 410, "media_expired"},
		{wasRefused(409, "not_connected", "x"), 409, "not_connected"},
		{wasRefused(502, "download_failed", "Downloading the file from WhatsApp failed"), 502, "download_failed"},
		{wasRefused(503, "gateway_unavailable", "x"), 503, "gateway_unavailable"},
		{wasRefused(404, "", "Not found."), 502, "wasla_not_found"},
	} {
		wa.fileAnswer = c.wasla
		client.WithToken(key).Get("/api/whatsapp/messages/WA-DOC/media").AssertStatus(c.status).AssertJSONPath("error", c.code)
	}

	wa.down = true
	client.WithToken(key).Get("/api/whatsapp/messages/WA-DOC/media").AssertStatus(http.StatusBadGateway).AssertJSONPath("error", "wasla_unreachable")
}

func TestWebhooksTellHowAFileFlokiSentTurnedOut(t *testing.T) {
	client := whatsappApp(t)
	fakeWasla(client)
	user := client.Create(factories.User)
	owner, number := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	send := func(name string) string {
		client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "212600000001", "media": map[string]any{"type": "document", "url": "http://files.internal/" + name, "mimetype": "application/pdf", "file_name": name},
		}).AssertAccepted()
		message, err := model.Query[models.WhatsappMessage]().WhereEq("body", "").OrderByDesc("id").First(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return *message.Ref
	}
	sentRef, failedRef := send("ok.pdf"), send("bad.pdf")

	postWebhook(t, client, event("message.sent", "evt-sent", number.SessionID, client.Now(), map[string]any{
		"id": "wasla-1", "reference": sentRef, "type": "document", "text": nil, "status": "sent", "wa_message_id": "WA-OUT",
		"media": map[string]any{"mimetype": "application/pdf", "size": 182344, "sha256": "4f1c", "file_name": "ok.pdf", "caption": "Facture"},
	})).AssertOK()
	postWebhook(t, client, event("message.failed", "evt-failed", number.SessionID, client.Now(), map[string]any{
		"id": "wasla-2", "reference": failedRef, "type": "document", "text": nil, "status": "failed", "error": "The number was logged out",
		"reason": "session_logged_out", "media": map[string]any{"mimetype": "application/pdf", "size": 9, "sha256": "aa", "file_name": "bad.pdf"},
	})).AssertOK()

	client.AssertDatabaseHas("whatsapp_messages", db.Values{"ref": sentRef, "status": "sent", "message_id": "WA-OUT"})
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"ref": failedRef, "status": "failed", "failure_reason": "session_logged_out", "error": "The number was logged out"})
	var sent models.WhatsappMessage
	for _, m := range messagesOf(t, client, number) {
		if m.Ref != nil && *m.Ref == sentRef {
			sent = m
		}
	}
	if media := sent.Media.V; media.Size != 182344 || media.SHA256 != "4f1c" || media.FileName != "ok.pdf" || sent.Kind != "document" {
		t.Fatalf("sent = %+v %+v", sent, media)
	}
}

func TestWaslaEventsOfAnyVersionParse(t *testing.T) {
	cases := map[string]string{
		"old message":  `{"id":"1","chat":"a@s.whatsapp.net","kind":"image","media":{"mimetype":"image/jpeg","size":10,"seconds":0}}`,
		"new message":  `{"id":"1","chat":"a@s.whatsapp.net","kind":"audio","media":{"mimetype":"audio/ogg","ptt":true,"sha256":"aa","downloadable":true,"download_path":"/api/v1/x"}}`,
		"no media":     `{"id":"1","chat":"a@s.whatsapp.net","kind":"text","text":"x"}`,
		"null media":   `{"id":"1","chat":"a@s.whatsapp.net","kind":"text","media":null}`,
		"unknown keys": `{"id":"1","chat":"a@s.whatsapp.net","kind":"image","media":{"mimetype":"image/png","width":10,"thumbnail":"x"},"future":true}`,
	}
	for name, body := range cases {
		event := wasla.Event{Data: []byte(body)}
		if _, err := wasla.Decode[wasla.Message](event); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	message, _ := wasla.Decode[wasla.Message](wasla.Event{Data: []byte(cases["new message"])})
	if m := message.Media; m == nil || !m.PTT || !m.Downloadable || m.DownloadPath != "/api/v1/x" || m.SHA256 != "aa" {
		t.Fatalf("media = %+v", m)
	}

	sent, err := wasla.Decode[wasla.Sent](wasla.Event{Data: []byte(`{"id":"w","type":"image","text":null,"media":{"mimetype":"image/png","size":3,"sha256":"aa"},"status":"failed","reason":"send_failed"}`)})
	if err != nil || sent.Type != "image" || sent.Media.Size != 3 || sent.Reason != "send_failed" || sent.Text != "" {
		t.Fatalf("sent = %+v, %v", sent, err)
	}
	old, err := wasla.Decode[wasla.Sent](wasla.Event{Data: []byte(`{"id":"w","text":"hi","status":"sent"}`)})
	if err != nil || old.Media != nil || old.Type != "" || old.Text != "hi" {
		t.Fatalf("old = %+v, %v", old, err)
	}
}

func TestWaslasMediaTypesAndLimits(t *testing.T) {
	for mimetype, want := range map[string]string{
		"image/jpeg": "image", "image/JPG": "image", "image/png": "image", "image/webp": "sticker", "video/mp4": "video",
		"audio/ogg; codecs=opus": "audio", "audio/mpeg": "audio", "application/ogg": "audio", "application/pdf": "document",
		"image/gif": "document", "": "document",
	} {
		if got := wasla.MediaTypeOf(mimetype); got != want {
			t.Errorf("MediaTypeOf(%q) = %s, want %s", mimetype, got, want)
		}
	}

	limits := wasla.LimitsFromEnv(func(name string) string {
		return map[string]string{"WASLA_MAX_IMAGE_BYTES": "1000", "WASLA_MAX_VIDEO_BYTES": "nope", "WASLA_MAX_AUDIO_BYTES": "-5"}[name]
	})
	if limits.Image != 1000 || limits.Video != wasla.DefaultLimits.Video || limits.Audio != wasla.DefaultLimits.Audio || limits.Document != 100<<20 ||
		limits.Sticker != 512000 || limits.Max() != 100<<20 {
		t.Fatalf("limits = %+v", limits)
	}
}

func TestBigFilesGetThroughTheRouteLimits(t *testing.T) {
	client := whatsappApp(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)
	big := bytes.Repeat([]byte("0123456789abcdef"), 17<<16)

	// Past the framework's defaults of 2 MiB for JSON and 16 MiB for a multipart body...
	client.WithToken(key).PostJSON("/api/whatsapp/messages", map[string]any{
		"to": "212600000001", "media": map[string]any{"data": base64.StdEncoding.EncodeToString(big[:3<<20]), "mimetype": "application/pdf", "file_name": "a.pdf"},
	}).AssertAccepted().AssertJSONPath("data.media.size", 3<<20)
	client.WithToken(key).
		Upload("/api/whatsapp/messages", url.Values{"to": {"212600000001"}, "mimetype": {"application/pdf"}}, webtest.File{Field: "file", Name: "big.pdf", Content: big}).
		AssertAccepted().AssertJSONPath("data.media.size", len(big))
	if len(wa.sends) != 2 {
		t.Fatalf("Wasla got %d messages", len(wa.sends))
	}
}

func TestAFileOverItsLimitIsRefusedWhenUploadedToo(t *testing.T) {
	client := appWithSmallLimits(t)
	wa := fakeWasla(client)
	user := client.Create(factories.User)
	owner, _ := linkedNumber(client, &user)
	key := apiKeyFor(t, client, &owner)

	client.WithToken(key).
		Upload("/api/whatsapp/messages", url.Values{"to": {"212600000001"}, "type": {"image"}, "mimetype": {"image/png"}},
			webtest.File{Field: "file", Name: "a.png", Content: bytes.Repeat([]byte("a"), 11)}).
		AssertStatus(http.StatusRequestEntityTooLarge).AssertJSONPath("error", "media_too_large")
	client.WithToken(key).
		Upload("/api/whatsapp/messages", url.Values{"to": {"212600000001"}, "text": {"hi"}}, webtest.File{Field: "file", Name: "a.pdf", Content: []byte("%PDF")}).
		AssertUnprocessable()
	wa.fake.AssertNothingSent()
}
