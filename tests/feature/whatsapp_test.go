package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
	"app/whatsapp"
)

type sendCall struct {
	SessionID string
	Out       whatsapp.Outgoing
}

type uploadCall struct {
	SessionID string
	Kind      string
	Size      int
}

type markReadCall struct {
	SessionID string
	Chat      string
	Sender    string
	IDs       []string
}

type fakeGateway struct {
	mu         sync.Mutex
	running    bool
	restoreErr error
	snapshots  map[string]whatsapp.Snapshot

	pairErr     error
	logoutErr   error
	sendErr     error
	uploadErr   error
	downloadErr error
	markReadErr error

	downloadData []byte

	sends     []sendCall
	uploads   []uploadCall
	markReads []markReadCall
	logouts   []string
	nextMsgID int
}

func newFakeGateway() *fakeGateway {
	return &fakeGateway{
		running:   true,
		snapshots: map[string]whatsapp.Snapshot{},
	}
}

func (g *fakeGateway) setSnapshot(id string, snap whatsapp.Snapshot) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.snapshots[id] = snap
}

func (g *fakeGateway) Start(context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.running = true
	return g.restoreErr
}

func (g *fakeGateway) Close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.running = false
}

func (g *fakeGateway) IsRunning() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.running
}

func (g *fakeGateway) RestoreError() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.restoreErr
}

func (g *fakeGateway) Pair(_ context.Context, sessionID, phone string) (whatsapp.Snapshot, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.pairErr != nil {
		return whatsapp.Snapshot{}, g.pairErr
	}
	expires := time.Now().UTC().Add(time.Minute)
	snap := whatsapp.Snapshot{
		ID:          sessionID,
		Status:      whatsapp.StatusPairing,
		QR:          "2@fake-qr-token",
		QRImage:     "data:image/png;base64,ZmFrZQ==",
		QRExpiresAt: &expires,
	}
	if phone != "" {
		snap.PairCode = "ABCD-1234"
	}
	g.snapshots[sessionID] = snap
	return snap, nil
}

func (g *fakeGateway) Snapshot(sessionID string) (whatsapp.Snapshot, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	snap, ok := g.snapshots[sessionID]
	if !ok {
		return whatsapp.Snapshot{}, whatsapp.ErrNotFound
	}
	return snap, nil
}

func (g *fakeGateway) List() []whatsapp.Snapshot {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]whatsapp.Snapshot, 0, len(g.snapshots))
	for _, s := range g.snapshots {
		out = append(out, s)
	}
	return out
}

func (g *fakeGateway) Logout(_ context.Context, sessionID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.logoutErr != nil {
		return g.logoutErr
	}
	delete(g.snapshots, sessionID)
	g.logouts = append(g.logouts, sessionID)
	return nil
}

func (g *fakeGateway) Send(_ context.Context, sessionID string, out whatsapp.Outgoing) (whatsapp.Sent, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sends = append(g.sends, sendCall{SessionID: sessionID, Out: out})
	if g.sendErr != nil {
		return whatsapp.Sent{}, g.sendErr
	}
	g.nextMsgID++
	return whatsapp.Sent{
		MessageID: fmt.Sprintf("WA-SENT-%d", g.nextMsgID),
		Timestamp: time.Now().UTC(),
		Chat:      out.To,
	}, nil
}

func (g *fakeGateway) Upload(_ context.Context, sessionID, kind string, data []byte) (whatsapp.Uploaded, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.uploads = append(g.uploads, uploadCall{SessionID: sessionID, Kind: kind, Size: len(data)})
	if g.uploadErr != nil {
		return whatsapp.Uploaded{}, g.uploadErr
	}
	return whatsapp.Uploaded{
		URL:           "https://mmg.whatsapp.net/o1/v/t62/test",
		DirectPath:    "/o1/v/t62/test",
		MediaKey:      []byte("0123456789abcdef0123456789abcdef"),
		FileSHA256:    []byte("sha256-test"),
		FileEncSHA256: []byte("encsha256-test"),
		FileLength:    uint64(len(data)),
	}, nil
}

func (g *fakeGateway) Download(_ context.Context, _ string, _ whatsapp.MediaRef) ([]byte, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.downloadErr != nil {
		return nil, g.downloadErr
	}
	return g.downloadData, nil
}

func (g *fakeGateway) MarkRead(_ context.Context, sessionID, chat, sender string, ids []string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.markReads = append(g.markReads, markReadCall{SessionID: sessionID, Chat: chat, Sender: sender, IDs: ids})
	return g.markReadErr
}

func whatsappApp(t *testing.T, opts ...laraveltest.Option) (*laraveltest.Client, *fakeGateway) {
	t.Helper()
	client := tests.New(t, opts...)
	gw := newFakeGateway()
	engine := services.From(client.Context()).WhatsApp
	engine.Gateway = gw
	engine.Jitter = 0
	return client, gw
}

func linkedNumber(client *laraveltest.Client, user *models.User) (models.WhatsappClient, models.WhatsappNumber) {
	waClient := client.Create(factories.WhatsappClient.For(user, "user"))
	number := models.WhatsappNumber{
		UserID:           user.ID,
		WhatsappClientID: waClient.ID,
		SessionID:        actions.NewSessionID(),
		Name:             "Support",
		Status:           models.NumberConnected,
		Phone:            new("212600000000"),
		JID:              new("212600000000@s.whatsapp.net"),
	}
	if err := model.Create(client.Context(), &number); err != nil {
		panic(err)
	}
	return waClient, number
}

func createAPIKey(client *laraveltest.Client, waClient models.WhatsappClient) string {
	raw, prefix, hash := actions.NewAPIKey()
	key := models.WhatsappAPIKey{
		WhatsappClientID: waClient.ID,
		Name:             "Shop API",
		Prefix:           prefix,
		Hash:             hash,
	}
	if err := model.Create(client.Context(), &key); err != nil {
		panic(err)
	}
	return raw
}

func TestClientsAndNumbersLifecycleAndPairing(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)

	// Create client
	client.ActingAs(&user).PostJSON("/whatsapp/clients", map[string]any{"name": "Simac Shoes"}).
		AssertRedirect("/whatsapp/clients")
	client.AssertDatabaseHas("whatsapp_clients", db.Values{"name": "Simac Shoes", "user_id": user.ID})

	waClient, err := model.Query[models.WhatsappClient]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Create number -> triggers QR pairing
	res := client.ActingAs(&user).PostJSON(fmt.Sprintf("/whatsapp/clients/%d/numbers", waClient.ID), map[string]any{"name": "Sales"})
	res.AssertOK().AssertInertia("whatsapp/Number")

	number, err := model.Query[models.WhatsappNumber]().WhereEq("whatsapp_client_id", waClient.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if number.Status != models.NumberPairing || number.QR == nil || *number.QR != "2@fake-qr-token" {
		t.Fatalf("expected pairing state with QR, got status=%s qr=%v", number.Status, number.QR)
	}

	// Request phone pairing code
	client.ActingAs(&user).PostJSON(fmt.Sprintf("/whatsapp/numbers/%d/pairing", number.ID), map[string]any{"phone": "+212 600-112233"}).
		AssertRedirect(fmt.Sprintf("/whatsapp/numbers/%d", number.ID))
	number, _ = model.Find[models.WhatsappNumber](client.Context(), number.ID)
	if number.PairCode == nil || *number.PairCode != "ABCD-1234" {
		t.Fatalf("expected pair code ABCD-1234, got %v", number.PairCode)
	}

	// Cannot delete client while it has numbers
	client.ActingAs(&user).Delete(fmt.Sprintf("/whatsapp/clients/%d", waClient.ID)).
		AssertRedirect("/whatsapp/clients")
	client.AssertDatabaseHas("whatsapp_clients", db.Values{"id": waClient.ID})

	// Unlink number
	client.ActingAs(&user).Delete(fmt.Sprintf("/whatsapp/numbers/%d/pairing", number.ID)).
		AssertRedirect(fmt.Sprintf("/whatsapp/numbers/%d", number.ID))
	number, _ = model.Find[models.WhatsappNumber](client.Context(), number.ID)
	if number.Status != models.NumberLoggedOut {
		t.Fatalf("expected logged_out after unlink, got %s", number.Status)
	}
	if len(gw.logouts) != 1 {
		t.Fatalf("expected 1 gateway logout call, got %d", len(gw.logouts))
	}

	// Delete number, then delete client
	client.ActingAs(&user).Delete(fmt.Sprintf("/whatsapp/numbers/%d", number.ID)).
		AssertRedirect("/whatsapp/clients")
	client.AssertDatabaseMissing("whatsapp_numbers", db.Values{"id": number.ID})

	client.ActingAs(&user).Delete(fmt.Sprintf("/whatsapp/clients/%d", waClient.ID)).
		AssertRedirect("/whatsapp/clients")
	client.AssertDatabaseMissing("whatsapp_clients", db.Values{"id": waClient.ID})
}

func TestUnlinkedExistingNumberRefreshesGracefullyWithoutCrashing(t *testing.T) {
	client, _ := whatsappApp(t)
	user := client.Create(factories.User)
	// Simulate a pre-migration number that was linked in Wasla but has no whatsmeow session in Floki yet.
	_, number := linkedNumber(client, &user)

	if err := actions.RefreshNumber(client.Context(), &number); err != nil {
		t.Fatalf("RefreshNumber should not fail for missing session: %v", err)
	}

	reloaded, err := model.Find[models.WhatsappNumber](client.Context(), number.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Status != models.NumberDisconnected || reloaded.Error == nil {
		t.Fatalf("expected disconnected with helpful message, got status=%s err=%v", reloaded.Status, reloaded.Error)
	}
}

func TestAPISendQueuesWithPacingAndWorkerDelivers(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	waClient, number := linkedNumber(client, &user)
	apiKey := createAPIKey(client, waClient)

	// Send two messages back-to-back to verify 15s pacing.
	for i, body := range []string{"First message", "Second message"} {
		client.WithHeader("Authorization", "Bearer "+apiKey).
			PostJSON("/api/whatsapp/messages", map[string]any{
				"to":   "+212 600-111222",
				"text": body,
			}).
			AssertStatus(http.StatusAccepted).
			AssertJSONPath("data.status", models.MessageQueued).
			AssertJSONPath("data.text", body)
		_ = i
	}

	msgs, err := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_number_id", number.ID).OrderBy("id").Get(client.Context())
	if err != nil || len(msgs) != 2 {
		t.Fatalf("expected 2 queued messages, got %d (err=%v)", len(msgs), err)
	}
	if msgs[0].ScheduledAt == nil || msgs[1].ScheduledAt == nil {
		t.Fatal("expected scheduled_at to be populated for both messages")
	}
	gap := msgs[1].ScheduledAt.Sub(*msgs[0].ScheduledAt)
	if gap < 15*time.Second {
		t.Fatalf("expected at least 15s pacing between slots, got %s", gap)
	}

	// Process due messages now: only the first one is due immediately.
	if err := actions.ProcessOutboundWhatsAppMessages(client.Context()); err != nil {
		t.Fatal(err)
	}
	if len(gw.sends) != 1 || gw.sends[0].Out.Text != "First message" {
		t.Fatalf("expected only first message sent immediately, got %+v", gw.sends)
	}

	// Advance time by 16s and process again: second message is now sent.
	client.Travel(16 * time.Second)
	if err := actions.ProcessOutboundWhatsAppMessages(client.Context()); err != nil {
		t.Fatal(err)
	}
	if len(gw.sends) != 2 || gw.sends[1].Out.Text != "Second message" {
		t.Fatalf("expected second message sent after pacing window, got %+v", gw.sends)
	}

	first, _ := model.Find[models.WhatsappMessage](client.Context(), msgs[0].ID)
	if first.Status != models.MessageSent || first.MessageID == nil || *first.MessageID != "WA-SENT-1" {
		t.Fatalf("expected first message sent with WA-SENT-1, got status=%s id=%v", first.Status, first.MessageID)
	}
}

func TestOutboundWorkerRetriesAndFailsOnPermanentError(t *testing.T) {
	client, gw := whatsappApp(t)
	user := client.Create(factories.User)
	waClient, number := linkedNumber(client, &user)
	apiKey := createAPIKey(client, waClient)

	client.WithHeader("X-Api-Key", apiKey).
		PostJSON("/api/whatsapp/messages", map[string]any{
			"to":   "+212 600-999888",
			"text": "Retry me",
		}).
		AssertStatus(http.StatusAccepted)

	gw.sendErr = whatsapp.ErrNotConnected
	if err := actions.ProcessOutboundWhatsAppMessages(client.Context()); err != nil {
		t.Fatal(err)
	}
	msg, _ := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_number_id", number.ID).First(client.Context())
	if msg.Status != models.MessageQueued || msg.Attempts == nil || *msg.Attempts != 1 {
		t.Fatalf("expected message to stay queued with attempts=1, got status=%s attempts=%v", msg.Status, msg.Attempts)
	}

	// Permanent error marks it failed immediately.
	gw.sendErr = whatsapp.ErrInvalidPhone
	client.Travel(2 * time.Minute)
	if err := actions.ProcessOutboundWhatsAppMessages(client.Context()); err != nil {
		t.Fatal(err)
	}
	msg, _ = model.Find[models.WhatsappMessage](client.Context(), msg.ID)
	if msg.Status != models.MessageFailed || msg.FailureReason == nil || *msg.FailureReason != "invalid_recipient" {
		t.Fatalf("expected failed invalid_recipient, got status=%s reason=%v", msg.Status, msg.FailureReason)
	}
}

func TestEngineEventsRecordMessagesChangesReceiptsAndHistory(t *testing.T) {
	client, _ := whatsappApp(t)
	user := client.Create(factories.User)
	_, number := linkedNumber(client, &user)
	now := client.Now().UTC()

	// 1. Pending reaction arrives BEFORE its message.
	if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
		Type:       whatsapp.EventMessage,
		Session:    number.SessionID,
		OccurredAt: now,
		Data: &whatsapp.MessageData{
			ID:        "REACT-1",
			Chat:      "212600123456@s.whatsapp.net",
			Sender:    "212600123456@s.whatsapp.net",
			Kind:      whatsapp.KindReaction,
			Text:      "🔥",
			TargetID:  "IN-1",
			Timestamp: now,
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 2. Target message arrives and picks up the pending reaction.
	if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
		Type:       whatsapp.EventMessage,
		Session:    number.SessionID,
		OccurredAt: now,
		Data: &whatsapp.MessageData{
			ID:        "IN-1",
			Chat:      "212600123456@s.whatsapp.net",
			Sender:    "212600123456@s.whatsapp.net",
			PushName:  "Salma",
			Kind:      whatsapp.KindText,
			Text:      "Salam!",
			Timestamp: now,
		},
	}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[models.WhatsappMessage]().WhereEq("message_id", "IN-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Reactions == nil || stored.Reactions.V["212600123456@s.whatsapp.net"] != "🔥" {
		t.Fatalf("expected pending reaction applied, got %+v", stored.Reactions)
	}

	// 3. Edit updates body & edited_at.
	if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
		Type:       whatsapp.EventMessage,
		Session:    number.SessionID,
		OccurredAt: now.Add(time.Minute),
		Data: &whatsapp.MessageData{
			ID:        "EDIT-1",
			Chat:      "212600123456@s.whatsapp.net",
			Sender:    "212600123456@s.whatsapp.net",
			Kind:      whatsapp.KindEdit,
			Text:      "Salam alaikom!",
			TargetID:  "IN-1",
			Timestamp: now.Add(time.Minute),
		},
	}); err != nil {
		t.Fatal(err)
	}
	stored, _ = model.Find[models.WhatsappMessage](client.Context(), stored.ID)
	if stored.Body != "Salam alaikom!" || stored.EditedAt == nil {
		t.Fatalf("expected edited message, got body=%q edited_at=%v", stored.Body, stored.EditedAt)
	}

	// 4. Receipt advances outbound message status sent -> delivered -> read.
	chat, _ := model.Query[models.WhatsappChat]().WhereEq("whatsapp_number_id", number.ID).First(client.Context())
	outMsg := models.WhatsappMessage{
		WhatsappNumberID: number.ID,
		WhatsappChatID:   chat.ID,
		MessageID:        new("OUT-1"),
		Direction:        models.MessageOut,
		Body:             "Hello",
		Kind:             whatsapp.KindText,
		SentAt:           now,
		Status:           models.MessageSent,
	}
	if err := model.Create(client.Context(), &outMsg); err != nil {
		t.Fatal(err)
	}

	if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
		Type:    whatsapp.EventReceipt,
		Session: number.SessionID,
		Data: &whatsapp.ReceiptData{
			Chat:       chat.ChatJID,
			MessageIDs: []string{"OUT-1"},
			Status:     "read",
			Timestamp:  now.Add(2 * time.Minute),
		},
	}); err != nil {
		t.Fatal(err)
	}
	outMsg, _ = model.Find[models.WhatsappMessage](client.Context(), outMsg.ID)
	if outMsg.Status != models.MessageRead {
		t.Fatalf("expected read status, got %s", outMsg.Status)
	}

	// 5. History sync imports conversations without incrementing unread.
	if err := actions.HandleEngineEvent(client.Context(), whatsapp.Event{
		Type:    whatsapp.EventHistorySync,
		Session: number.SessionID,
		Data: &whatsapp.HistoryData{
			Conversations: []whatsapp.HistoryConversation{
				{
					Chat: "212600555666@s.whatsapp.net",
					Name: "History Contact",
					Messages: []whatsapp.MessageData{
						{
							ID:        "HIST-1",
							Chat:      "212600555666@s.whatsapp.net",
							Sender:    "212600555666@s.whatsapp.net",
							Kind:      whatsapp.KindText,
							Text:      "Old message",
							Timestamp: now.Add(-24 * time.Hour),
							History:   true,
						},
					},
				},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "HIST-1", "body": "Old message"})
}
