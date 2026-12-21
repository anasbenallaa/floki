package feature_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/whatsapp"
)

func samplePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			img.Set(x, y, color.RGBA{R: 10, G: 180, B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAPISendMediaUploadsBeforeQueueingAndNeverStoresRawBytes(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	waClient, number := linkedNumber(client, &user)
	apiKey := createAPIKey(client, waClient)
	pngBytes := samplePNG(t)

	client.WithHeader("Authorization", "Bearer "+apiKey).
		PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "+212 600-111222",
			"media": map[string]any{
				"type":     "image",
				"mimetype": "image/png",
				"caption":  "Logo",
				"data":     base64.StdEncoding.EncodeToString(pngBytes),
			},
		}).
		AssertStatus(http.StatusAccepted).
		AssertJSONPath("data.type", "image").
		AssertJSONPath("data.status", models.MessageQueued).
		AssertJSONPath("data.caption", "Logo")

	if len(gw.uploads) != 1 || gw.uploads[0].Kind != whatsapp.MediaImage || gw.uploads[0].Size != len(pngBytes) {
		t.Fatalf("expected 1 image upload before queueing, got %+v", gw.uploads)
	}

	// Worker sends the queued media message and clears outgoing_media afterwards.
	if err := actions.ProcessOutboundWhatsAppMessages(client.Context()); err != nil {
		t.Fatal(err)
	}
	if len(gw.sends) != 1 || gw.sends[0].Out.Media == nil || gw.sends[0].Out.Media.Caption != "Logo" {
		t.Fatalf("expected 1 media send, got %+v", gw.sends)
	}

	msg, err := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_number_id", number.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if msg.Status != models.MessageSent || msg.OutgoingMedia != nil {
		t.Fatalf("expected sent with cleared outgoing_media, got status=%s outgoing_media=%v", msg.Status, msg.OutgoingMedia)
	}
}

func TestAPISendMediaValidationAndUploadErrors(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	waClient, _ := linkedNumber(client, &user)
	apiKey := createAPIKey(client, waClient)
	pngBytes := samplePNG(t)

	// Unsupported image MIME (WebP as image)
	client.WithHeader("Authorization", "Bearer "+apiKey).
		PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "+212 600-111222",
			"media": map[string]any{
				"type":     "image",
				"mimetype": "image/webp",
				"data":     base64.StdEncoding.EncodeToString(pngBytes),
			},
		}).
		AssertStatus(http.StatusUnsupportedMediaType).
		AssertJSONPath("error", whatsapp.CodeUnsupportedType)

	// Document missing file_name
	client.WithHeader("Authorization", "Bearer "+apiKey).
		PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "+212 600-111222",
			"media": map[string]any{
				"type":     "document",
				"mimetype": "application/pdf",
				"data":     base64.StdEncoding.EncodeToString([]byte("%PDF-1.4")),
			},
		}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("error", whatsapp.CodeInvalidMedia)

	// Number offline during upload returns 409 Conflict
	gw.uploadErr = whatsapp.ErrNotConnected
	client.WithHeader("Authorization", "Bearer "+apiKey).
		PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "+212 600-111222",
			"media": map[string]any{
				"type":     "image",
				"mimetype": "image/png",
				"data":     base64.StdEncoding.EncodeToString(pngBytes),
			},
		}).
		AssertStatus(http.StatusConflict).
		AssertJSONPath("error", whatsapp.CodeNotConnected)

	// WhatsApp upload error returns 502 Bad Gateway
	gw.uploadErr = &whatsapp.UploadError{Err: errors.New("media server 500")}
	client.WithHeader("Authorization", "Bearer "+apiKey).
		PostJSON("/api/whatsapp/messages", map[string]any{
			"to": "+212 600-111222",
			"media": map[string]any{
				"type":     "image",
				"mimetype": "image/png",
				"data":     base64.StdEncoding.EncodeToString(pngBytes),
			},
		}).
		AssertStatus(http.StatusBadGateway).
		AssertJSONPath("error", whatsapp.CodeUploadFailed)
}

func TestAPIMarkReadGroupsPerSenderAndUpdatesUnreadCount(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	waClient, number := linkedNumber(client, &user)
	apiKey := createAPIKey(client, waClient)
	now := client.Now().UTC()

	// Two incoming messages in a group from two different senders.
	for _, m := range []struct {
		id, sender string
	}{
		{"GRP-1", "212600000011@s.whatsapp.net"},
		{"GRP-2", "212600000022@s.whatsapp.net"},
	} {
		if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
			Type:       whatsapp.EventMessage,
			Session:    number.SessionID,
			OccurredAt: now,
			Data: &whatsapp.MessageData{
				ID:        m.id,
				Chat:      "120363012345@g.us",
				Sender:    m.sender,
				IsGroup:   true,
				Kind:      whatsapp.KindText,
				Text:      "Group msg",
				Timestamp: now,
			},
		}); err != nil {
			t.Fatal(err)
		}
	}

	client.WithHeader("Authorization", "Bearer "+apiKey).
		PostJSON("/api/whatsapp/chats/120363012345@g.us/read", map[string]any{}).
		AssertOK().
		AssertJSONPath("data.marked", 2)

	if len(gw.markReads) != 2 {
		t.Fatalf("expected 2 per-sender MarkRead calls in group, got %d", len(gw.markReads))
	}

	chat, _ := model.Query[models.WhatsappChat]().WhereEq("chat_jid", "120363012345@g.us").First(client.Context())
	if chat.UnreadCount != 0 {
		t.Fatalf("expected unread_count=0 after mark read, got %d", chat.UnreadCount)
	}
}

func TestAPIInboundMediaDownloadExpiryAndPruning(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	waClient, number := linkedNumber(client, &user)
	apiKey := createAPIKey(client, waClient)
	now := client.Now().UTC()

	// Inbound document event stores download keys in whatsapp_inbound_media.
	if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
		Type:       whatsapp.EventMessage,
		Session:    number.SessionID,
		OccurredAt: now,
		Data: &whatsapp.MessageData{
			ID:        "DOC-IN-1",
			Chat:      "212600111222@s.whatsapp.net",
			Sender:    "212600111222@s.whatsapp.net",
			Kind:      whatsapp.KindDocument,
			Timestamp: now,
			Media: &whatsapp.Media{
				MimeType: "application/pdf",
				FileName: "invoice.pdf",
				Size:     11,
				Ref: &whatsapp.MediaRef{
					Type:       whatsapp.MediaDocument,
					MimeType:   "application/pdf",
					DirectPath: "/v/t62.7118-24/doc",
					MediaKey:   []byte("secret-key"),
					FileLength: 11,
				},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("whatsapp_inbound_media", 1)

	// Successful download streams decrypted bytes with Content-Type and Content-Disposition.
	gw.downloadData = []byte("%PDF-1.4\nOK")
	res := client.WithHeader("Authorization", "Bearer "+apiKey).
		Get("/api/whatsapp/messages/DOC-IN-1/media")
	res.AssertOK()
	if res.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("expected application/pdf, got %q", res.Header.Get("Content-Type"))
	}
	if !bytes.Equal([]byte(res.Body), gw.downloadData) {
		t.Fatalf("unexpected downloaded bytes: %q", string([]byte(res.Body)))
	}

	// Expired media returns 410 Gone.
	gw.downloadErr = whatsapp.ErrMediaExpired
	client.WithHeader("Authorization", "Bearer "+apiKey).
		Get("/api/whatsapp/messages/DOC-IN-1/media").
		AssertStatus(http.StatusGone).
		AssertJSONPath("error", whatsapp.CodeMediaExpired)

	// Pruning deletes inbound media keys older than 90 days.
	if _, err := db.Table("whatsapp_inbound_media").Update(client.Context(), db.Values{
		"created_at": now.Add(-91 * 24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := actions.PruneInboundMedia(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("whatsapp_inbound_media", 0)
}
