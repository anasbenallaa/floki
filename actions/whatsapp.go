package actions

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	mathrand "math/rand/v2"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/whatsapp"
)

// ErrUnknownReply is the answer to a reply to a message that the chat doesn't have.
var ErrUnknownReply = errors.New("the message to reply to isn't in this chat")

// OutboundMaxAttempts is how many times Floki retries a queued outbound message before marking it failed.
const OutboundMaxAttempts = 5

// NewSessionID names a new WhatsApp number session.
func NewSessionID() string {
	return "floki-" + randomHex(12)
}

// NewAPIKey returns a new API key, the part of it that's shown to tell it apart, and the hash that's kept of it.
func NewAPIKey() (key, prefix, hash string) {
	key = "flk_" + randomHex(24)

	return key, key[:12], HashAPIKey(key)
}

func HashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))

	return hex.EncodeToString(sum[:])
}

func randomHex(bytes int) string {
	b := make([]byte, bytes)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

// ChatJID returns the JID of the chat with a phone number, given in international form with any punctuation, or the
// JID itself.
func ChatJID(to string) (string, bool) {
	to = strings.TrimSpace(to)
	if strings.Contains(to, "@") {
		return to, true
	}

	digits := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsDigit(r):
			return r
		case r == '+' || r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
			return -1
		}

		return 'x'
	}, to)
	if strings.Contains(digits, "x") || len(digits) < 7 || len(digits) > 15 {
		return "", false
	}

	return strings.TrimPrefix(digits, "00") + "@s.whatsapp.net", true
}

// EngineSink bridges asynchronous events from the embedded WhatsApp manager into Floki's database.
type EngineSink struct{}

func (EngineSink) Publish(ctx context.Context, event whatsapp.Event) {
	if err := HandleEngineEvent(ctx, event); err != nil {
		slog.Error("whatsapp event failed", "type", event.Type, "session", event.Session, "error", err)
	}
}

// EnsureWhatsAppEngine wires the event sink and starts the embedded whatsmeow manager (idempotent once running).
func EnsureWhatsAppEngine(ctx context.Context) error {
	engine := services.From(ctx).WhatsApp
	if manager, ok := engine.Gateway.(*whatsapp.Manager); ok {
		manager.SetSink(EngineSink{})
	}

	return engine.Gateway.Start(ctx)
}

// ShutdownWhatsAppEngine cleanly disconnects all active WhatsApp sessions on server shutdown.
func ShutdownWhatsAppEngine(ctx context.Context) error {
	services.From(ctx).WhatsApp.Gateway.Close()

	return nil
}

// PairNumber starts linking a number by QR code (or phone pairing code when phone is set) and stores the snapshot.
func PairNumber(ctx context.Context, number *models.WhatsappNumber, phone string) error {
	if err := EnsureWhatsAppEngine(ctx); err != nil {
		return err
	}

	snap, err := services.From(ctx).WhatsApp.Gateway.Pair(ctx, number.SessionID, phone)
	if err != nil {
		if snap.ID != "" {
			_ = applySnapshot(ctx, number, snap, date.Now(ctx))
		}
		return err
	}

	return applySnapshot(ctx, number, snap, date.Now(ctx))
}

// RefreshNumber syncs the live in-memory snapshot of a number into whatsapp_numbers.
// Existing numbers that have no device keys in Floki yet (e.g. previously linked in Wasla) are handled gracefully.
func RefreshNumber(ctx context.Context, number *models.WhatsappNumber) error {
	snap, err := services.From(ctx).WhatsApp.Gateway.Snapshot(number.SessionID)
	if errors.Is(err, whatsapp.ErrNotFound) {
		if number.Status == models.NumberConnected || number.Status == models.NumberConnecting {
			return model.Update(ctx, number, db.Values{
				"status": models.NumberDisconnected,
				"error":  "Number is not connected in Floki yet. Scan the QR code to link it.",
			})
		}
		return nil
	}
	if err != nil {
		return err
	}

	return applySnapshot(ctx, number, snap, date.Now(ctx))
}

// LogoutNumber unlinks a number from WhatsApp, deletes its device keys, and updates its status to logged_out.
func LogoutNumber(ctx context.Context, number *models.WhatsappNumber) error {
	if err := services.From(ctx).WhatsApp.Gateway.Logout(ctx, number.SessionID); err != nil {
		return err
	}

	return model.Update(ctx, number, db.Values{
		"status":    models.NumberLoggedOut,
		"jid":       nil,
		"qr":        nil,
		"qr_image":  nil,
		"pair_code": nil,
		"error":     nil,
	})
}

// Outgoing is a message to send from a number: a text, or a file with an optional caption in Text.
type Outgoing struct {
	ChatJID string
	Text    string
	// Media is the file to send. Its caption is Text.
	Media *Attachment
	// ReplyTo is WhatsApp's ID of the message of the chat to quote.
	ReplyTo string
	// ClientID is the client whose API key sent the message, if one did.
	ClientID *int64
}

// ReserveSlot takes the number's next free sending time: no sooner than its minimum interval after the slot before it,
// plus optional jitter. Locking the number row serializes concurrent sends per number without blocking other numbers.
func ReserveSlot(ctx context.Context, numberID int64) (time.Time, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (time.Time, error) {
		number, err := model.Query[models.WhatsappNumber]().WhereEq("id", numberID).LockForUpdate().First(ctx)
		if err != nil {
			return time.Time{}, err
		}

		engine := services.From(ctx).WhatsApp
		now := date.Now(ctx).UTC()
		slot := now
		if number.NextSendAt != nil && number.NextSendAt.After(now) {
			slot = *number.NextSendAt
		}
		if engine.Jitter > 0 {
			slot = slot.Add(mathrand.N(engine.Jitter + 1))
		}

		next := slot.Add(number.MinInterval(engine.MinIntervalSeconds))
		if err := model.Update(ctx, &number, db.Values{"next_send_at": next}); err != nil {
			return time.Time{}, err
		}

		return slot, nil
	})
}

// SendMessage validates and uploads any attachment (never storing raw bytes in DB), reserves a paced sending slot on
// the number, and queues the message in whatsapp_messages for the outbound worker to send.
func SendMessage(ctx context.Context, number *models.WhatsappNumber, out Outgoing) (models.WhatsappMessage, error) {
	chat, _, err := model.FirstOrCreate[models.WhatsappChat](ctx,
		db.Values{"whatsapp_number_id": number.ID, "chat_jid": out.ChatJID},
		db.Values{"is_group": strings.HasSuffix(out.ChatJID, "@g.us")},
	)
	if err != nil {
		return models.WhatsappMessage{}, err
	}

	var quoted *models.WhatsappMessage
	if out.ReplyTo != "" {
		found, err := model.Query[models.WhatsappMessage]().
			WhereEq("whatsapp_number_id", number.ID).
			WhereEq("whatsapp_chat_id", chat.ID).
			WhereEq("message_id", out.ReplyTo).
			First(ctx)
		if db.IsNotFound(err) {
			return models.WhatsappMessage{}, ErrUnknownReply
		}
		if err != nil {
			return models.WhatsappMessage{}, err
		}
		quoted = &found
	}

	now := date.Now(ctx).UTC()
	ref := "flk-" + randomHex(12)
	message := models.WhatsappMessage{
		WhatsappNumberID: number.ID,
		WhatsappChatID:   chat.ID,
		WhatsappClientID: out.ClientID,
		Ref:              &ref,
		Direction:        models.MessageOut,
		Body:             out.Text,
		Kind:             whatsapp.KindText,
		SentAt:           now,
		Status:           models.MessagePending,
	}
	if quoted != nil {
		message.QuotedMessageID = quoted.MessageID
		if quoted.SenderJID != nil {
			message.QuotedSender = quoted.SenderJID
		} else if quoted.Direction == models.MessageOut && number.JID != nil {
			message.QuotedSender = number.JID
		}
		message.QuotedPreview = new(preview(quoted.Body, quoted.Kind))
	}

	var encodedMedia *json.RawMessage
	if out.Media != nil {
		message.Kind = out.Media.Type
		message.Media = &db.JSON[models.MessageMedia]{V: out.Media.record()}

		uploaded, record, uploadErr := uploadAttachment(ctx, number, out.Media, out.Text)
		if uploadErr != nil {
			_, code, _ := Classify(uploadErr)
			message.Status = models.MessageFailed
			message.Error = new(limit(uploadErr.Error(), 255))
			message.FailureReason = nullableString(code)
			if err := model.Create(ctx, &message); err != nil {
				return models.WhatsappMessage{}, err
			}
			_ = touchChat(ctx, chat, message, true)
			return message, uploadErr
		}
		message.Media = &db.JSON[models.MessageMedia]{V: record}
		raw, err := json.Marshal(uploaded)
		if err != nil {
			return models.WhatsappMessage{}, err
		}
		rawMsg := json.RawMessage(raw)
		encodedMedia = &rawMsg
	}

	slot, err := ReserveSlot(ctx, number.ID)
	if err != nil {
		return models.WhatsappMessage{}, err
	}

	attempts := 0
	message.Status = models.MessageQueued
	message.ScheduledAt = &slot
	message.Attempts = &attempts
	message.OutgoingMedia = encodedMedia

	if err := model.Create(ctx, &message); err != nil {
		return models.WhatsappMessage{}, err
	}
	if err := touchChat(ctx, chat, message, true); err != nil {
		return message, err
	}

	return message, nil
}

// ProcessOutboundWhatsAppMessages sends due queued outbound messages through the embedded WhatsApp engine.
func ProcessOutboundWhatsAppMessages(ctx context.Context) error {
	if err := EnsureWhatsAppEngine(ctx); err != nil {
		return err
	}

	now := date.Now(ctx).UTC()
	due, err := model.Query[models.WhatsappMessage]().
		WhereEq("direction", models.MessageOut).
		WhereEq("status", models.MessageQueued).
		WhereGroup(func(q *model.Builder[models.WhatsappMessage]) *model.Builder[models.WhatsappMessage] {
			return q.WhereNull("scheduled_at").OrWhereLe("scheduled_at", now)
		}).
		OrderBy("scheduled_at").
		OrderBy("id").
		Limit(20).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, msg := range due {
		if err := sendQueuedMessage(ctx, msg); err != nil {
			slog.Warn("whatsapp outbound send failed", "message_id", msg.ID, "error", err)
		}
	}

	return nil
}

func sendQueuedMessage(ctx context.Context, message models.WhatsappMessage) error {
	number, err := model.Find[models.WhatsappNumber](ctx, message.WhatsappNumberID)
	if db.IsNotFound(err) {
		return markOutboundFailed(ctx, &message, "session_gone", "WhatsApp number was deleted")
	}
	if err != nil {
		return err
	}

	chat, err := model.Find[models.WhatsappChat](ctx, message.WhatsappChatID)
	if db.IsNotFound(err) {
		return markOutboundFailed(ctx, &message, "invalid_recipient", "WhatsApp chat was deleted")
	}
	if err != nil {
		return err
	}

	attempts := 1
	if message.Attempts != nil {
		attempts = *message.Attempts + 1
	}

	out := whatsapp.Outgoing{To: chat.ChatJID, Text: message.Body}
	if message.OutgoingMedia != nil && len(*message.OutgoingMedia) > 0 {
		var media whatsapp.OutgoingMedia
		if err := json.Unmarshal(*message.OutgoingMedia, &media); err != nil {
			return markOutboundFailed(ctx, &message, "invalid_media", "stored media payload is invalid")
		}
		out.Text = ""
		out.Media = &media
	}
	if message.QuotedMessageID != nil && *message.QuotedMessageID != "" {
		out.ReplyTo = &whatsapp.ReplyTo{
			ID:     *message.QuotedMessageID,
			Sender: deref(message.QuotedSender),
			Text:   deref(message.QuotedPreview),
		}
	}

	sent, err := services.From(ctx).WhatsApp.Gateway.Send(ctx, number.SessionID, out)
	if err != nil {
		switch {
		case errors.Is(err, whatsapp.ErrInvalidPhone):
			return markOutboundFailed(ctx, &message, "invalid_recipient", err.Error())
		case errors.Is(err, whatsapp.ErrNotFound):
			return markOutboundFailed(ctx, &message, "session_gone", err.Error())
		case attempts >= OutboundMaxAttempts:
			reason := "send_failed"
			if number.Status == models.NumberLoggedOut || !number.IsLinked() {
				reason = "session_logged_out"
			}
			return markOutboundFailed(ctx, &message, reason, err.Error())
		default:
			// Reschedule using a fresh paced slot (at least 30s backoff) so outages don't burst on reconnect.
			slot, slotErr := ReserveSlot(ctx, number.ID)
			backoff := date.Now(ctx).UTC().Add(30 * time.Second)
			if slotErr != nil || slot.Before(backoff) {
				slot = backoff
			}
			return model.Update(ctx, &message, db.Values{
				"attempts":     attempts,
				"scheduled_at": slot,
				"error":        limit(err.Error(), 255),
			})
		}
	}

	sentAt := sent.Timestamp.UTC()
	if sentAt.IsZero() {
		sentAt = date.Now(ctx).UTC()
	}
	if err := model.Update(ctx, &message, db.Values{
		"status":         models.MessageSent,
		"message_id":     nullable(sent.MessageID),
		"sent_at":        sentAt,
		"attempts":       attempts,
		"error":          nil,
		"failure_reason": nil,
		"outgoing_media": nil,
	}); err != nil {
		return err
	}
	if sent.MessageID != "" {
		return applyPendingChanges(ctx, &number, sent.MessageID)
	}

	return nil
}

func markOutboundFailed(ctx context.Context, message *models.WhatsappMessage, reason, errText string) error {
	return model.Update(ctx, message, db.Values{
		"status":         models.MessageFailed,
		"failure_reason": nullable(reason),
		"error":          nullable(limit(errText, 255)),
		"outgoing_media": nil,
	})
}

// HandleEngineEvent applies one asynchronous event from the embedded WhatsApp manager to Floki's database.
func HandleEngineEvent(ctx context.Context, event whatsapp.Event) error {
	number, err := model.Query[models.WhatsappNumber]().WhereEq("session_id", event.Session).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	at := event.OccurredAt
	if at.IsZero() {
		at = date.Now(ctx).UTC()
	}

	switch event.Type {
	case whatsapp.EventSessionStatus:
		status, ok := event.Data.(*whatsapp.StatusData)
		if !ok || status == nil || status.Status == "" {
			return nil
		}
		return applyStatusData(ctx, &number, status, at)
	case whatsapp.EventMessage:
		msg, ok := event.Data.(*whatsapp.MessageData)
		if !ok || msg == nil {
			return nil
		}
		return db.Transaction(ctx, func(ctx context.Context) error {
			if err := RememberInboundMedia(ctx, number.SessionID, msg.Chat, []*whatsapp.MessageData{msg}); err != nil {
				return err
			}
			return storeMessage(ctx, &number, *msg, !msg.History, at)
		})
	case whatsapp.EventHistorySync:
		history, ok := event.Data.(*whatsapp.HistoryData)
		if !ok || history == nil {
			return nil
		}
		return db.Transaction(ctx, func(ctx context.Context) error {
			return storeHistory(ctx, &number, *history, at)
		})
	case whatsapp.EventReceipt:
		receipt, ok := event.Data.(*whatsapp.ReceiptData)
		if !ok || receipt == nil {
			return nil
		}
		return storeReceipt(ctx, &number, *receipt)
	}

	return nil
}

func applySnapshot(ctx context.Context, number *models.WhatsappNumber, snap whatsapp.Snapshot, at time.Time) error {
	return applyStatusData(ctx, number, &whatsapp.StatusData{
		Status:      snap.Status,
		JID:         snap.JID,
		Phone:       snap.Phone,
		PushName:    snap.PushName,
		Reason:      snap.Error,
		QR:          snap.QR,
		QRImage:     snap.QRImage,
		QRExpiresAt: snap.QRExpiresAt,
		PairCode:    snap.PairCode,
	}, at)
}

func applyStatusData(ctx context.Context, number *models.WhatsappNumber, s *whatsapp.StatusData, at time.Time) error {
	if number.StatusChangedAt != nil && at.Before(*number.StatusChangedAt) {
		return nil
	}

	status := string(s.Status)
	values := db.Values{
		"status":            status,
		"status_changed_at": at,
		"last_seen_at":      date.Now(ctx).UTC(),
	}
	if s.JID != "" {
		values["jid"] = s.JID
	}
	if s.Phone != "" {
		values["phone"] = s.Phone
	}
	if s.PushName != "" {
		values["display_name"] = limit(s.PushName, 255)
	}
	if status == models.NumberPairing {
		values["qr"] = nullable(s.QR)
		qrImg := s.QRImage
		if qrImg == "" && s.QR != "" {
			qrImg = whatsapp.QRImage(s.QR)
		}
		values["qr_image"] = nullable(qrImg)
		values["qr_expires_at"] = s.QRExpiresAt
		values["pair_code"] = nullable(s.PairCode)
	} else {
		values["qr"] = nil
		values["qr_image"] = nil
		values["qr_expires_at"] = nil
		values["pair_code"] = nil
	}
	if status == models.NumberConnected {
		values["error"] = nil
	} else if s.Reason != "" {
		values["error"] = limit(s.Reason, 255)
	}
	if status == models.NumberLoggedOut {
		values["jid"] = nil
	}

	return model.Update(ctx, number, values)
}

func storeMessage(ctx context.Context, number *models.WhatsappNumber, m whatsapp.MessageData, live bool, at time.Time) error {
	if m.ID == "" || m.Chat == "" {
		return nil
	}

	switch m.Kind {
	case whatsapp.KindReaction, whatsapp.KindEdit, whatsapp.KindRevoke:
		return changeMessage(ctx, number, m, changeTime(m, at))
	}

	chat, err := findChat(ctx, number, m.Chat, m.IsGroup, chatName(m))
	if err != nil {
		return err
	}

	raw, _ := json.Marshal(m)
	kind := cmp.Or(m.Kind, whatsapp.KindText)
	message := db.Values{
		"whatsapp_number_id": number.ID,
		"whatsapp_chat_id":   chat.ID,
		"message_id":         m.ID,
		"direction":          models.MessageIn,
		"sender_jid":         nullable(m.Sender),
		"sender_name":        nullable(limit(m.PushName, 255)),
		"body":               m.Text,
		"kind":               kind,
		"sent_at":            timestamp(ctx, m.Timestamp),
		"status":             models.MessageReceived,
		"edited_at":          m.EditedAt,
		"raw":                string(raw),
		"created_at":         date.Now(ctx),
		"updated_at":         date.Now(ctx),
	}
	if m.FromMe {
		message["direction"] = models.MessageOut
		message["status"] = models.MessageSent
	}
	if m.Media != nil {
		message["media"] = db.NewJSON(mediaOf(*m.Media))
	}
	if m.Quoted != nil && m.Quoted.ID != "" {
		message["quoted_message_id"] = m.Quoted.ID
		message["quoted_sender"] = nullable(m.Quoted.Sender)
		message["quoted_preview"] = nullable(preview(m.Quoted.Text, cmp.Or(m.Quoted.Kind, whatsapp.KindText)))
	}

	inserted, err := db.Table("whatsapp_messages").InsertOrIgnore(ctx, message)
	if err != nil {
		return err
	}
	if err := applyPendingChanges(ctx, number, m.ID); err != nil {
		return err
	}
	if inserted == 0 {
		return keepDownload(ctx, number, m)
	}

	stored := models.WhatsappMessage{
		Body: m.Text, Kind: kind, SentAt: timestamp(ctx, m.Timestamp), Direction: message["direction"].(string),
	}

	return touchChat(ctx, chat, stored, live)
}

const pendingChangeLifetime = 7 * 24 * time.Hour

func changeTime(m whatsapp.MessageData, at time.Time) time.Time {
	if m.Kind == whatsapp.KindEdit && m.EditedAt != nil {
		return m.EditedAt.UTC()
	}
	if !m.Timestamp.IsZero() {
		return m.Timestamp.UTC()
	}

	return at
}

type change struct {
	kind       string
	actor      string
	body       string
	occurredAt time.Time
}

func changeOf(m whatsapp.MessageData, at time.Time) change {
	c := change{kind: m.Kind, body: m.Text, occurredAt: at}
	if m.Kind == whatsapp.KindReaction {
		c.actor = m.Sender
		if m.FromMe || c.actor == "" {
			c.actor = "me"
		}
	}

	return c
}

func changeMessage(ctx context.Context, number *models.WhatsappNumber, m whatsapp.MessageData, at time.Time) error {
	if m.TargetID == "" {
		return nil
	}

	target, err := findTarget(ctx, number, m.TargetID)
	if db.IsNotFound(err) {
		return keepPendingChange(ctx, number, m.TargetID, changeOf(m, at))
	}
	if err != nil {
		return err
	}

	return applyChanges(ctx, &target, []change{changeOf(m, at)})
}

func findTarget(ctx context.Context, number *models.WhatsappNumber, messageID string) (models.WhatsappMessage, error) {
	return model.Query[models.WhatsappMessage]().
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("message_id", messageID).
		First(ctx)
}

func keepPendingChange(ctx context.Context, number *models.WhatsappNumber, targetID string, c change) error {
	now := date.Now(ctx)
	if _, err := db.Table("whatsapp_pending_changes").WhereLt("created_at", now.Add(-pendingChangeLifetime)).Delete(ctx); err != nil {
		return err
	}

	inserted, err := db.Table("whatsapp_pending_changes").InsertOrIgnore(ctx, db.Values{
		"whatsapp_number_id": number.ID, "target_message_id": targetID, "kind": c.kind, "actor": c.actor,
		"body": nullable(c.body), "occurred_at": c.occurredAt, "created_at": now,
	})
	if err != nil || inserted > 0 {
		return err
	}

	_, err = db.Table("whatsapp_pending_changes").
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("target_message_id", targetID).
		WhereEq("kind", c.kind).
		WhereEq("actor", c.actor).
		WhereLt("occurred_at", c.occurredAt).
		Update(ctx, db.Values{"body": nullable(c.body), "occurred_at": c.occurredAt, "created_at": now})

	return err
}

func applyPendingChanges(ctx context.Context, number *models.WhatsappNumber, messageID string) error {
	if messageID == "" {
		return nil
	}

	pending := func() *db.Query {
		return db.Table("whatsapp_pending_changes").
			WhereEq("whatsapp_number_id", number.ID).
			WhereEq("target_message_id", messageID)
	}
	rows, err := model.Query[models.WhatsappPendingChange]().
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("target_message_id", messageID).
		WhereGe("created_at", date.Now(ctx).Add(-pendingChangeLifetime)).
		OrderBy("occurred_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	changes := make([]change, 0, len(rows))
	for _, row := range rows {
		c := change{kind: row.Kind, actor: row.Actor, occurredAt: row.OccurredAt}
		if row.Body != nil {
			c.body = *row.Body
		}
		changes = append(changes, c)
	}
	if len(changes) == 0 {
		return nil
	}

	target, err := findTarget(ctx, number, messageID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := applyChanges(ctx, &target, changes); err != nil {
		return err
	}

	_, err = pending().Delete(ctx)

	return err
}

func applyChanges(ctx context.Context, target *models.WhatsappMessage, changes []change) error {
	reactions := map[string]string{}
	if target.Reactions != nil {
		maps.Copy(reactions, target.Reactions.V)
	}
	times := map[string]time.Time{}
	if target.ReactionTimes != nil {
		maps.Copy(times, target.ReactionTimes.V)
	}
	values := db.Values{}
	body, editedAt, deletedAt := target.Body, target.EditedAt, target.DeletedAt

	for _, c := range changes {
		switch c.kind {
		case whatsapp.KindReaction:
			if last, ok := times[c.actor]; ok && c.occurredAt.Before(last) {
				continue
			}
			times[c.actor] = c.occurredAt
			if c.body == "" {
				delete(reactions, c.actor)
			} else {
				reactions[c.actor] = c.body
			}
			values["reactions"] = db.NewJSON(reactions)
			values["reaction_times"] = db.NewJSON(times)
		case whatsapp.KindEdit:
			if deletedAt != nil || (editedAt != nil && c.occurredAt.Before(*editedAt)) {
				continue
			}
			body, editedAt = c.body, new(c.occurredAt)
			values["body"], values["edited_at"] = c.body, c.occurredAt
		case whatsapp.KindRevoke:
			if deletedAt != nil {
				continue
			}
			body, deletedAt = "", new(c.occurredAt)
			values["body"], values["deleted_at"] = "", c.occurredAt
		}
	}
	if len(values) == 0 {
		return nil
	}

	if err := model.Update(ctx, target, values); err != nil {
		return err
	}
	target.Body, target.EditedAt, target.DeletedAt = body, editedAt, deletedAt

	return nil
}

func storeHistory(ctx context.Context, number *models.WhatsappNumber, history whatsapp.HistoryData, at time.Time) error {
	for _, c := range history.Conversations {
		if c.Chat == "" {
			continue
		}
		chat, err := findChat(ctx, number, c.Chat, strings.HasSuffix(c.Chat, "@g.us"), c.Name)
		if err != nil {
			return err
		}
		unread := int(c.UnreadCount)
		if unread > 0 && chat.UnreadCount != unread {
			if err := model.Update(ctx, &chat, db.Values{"unread_count": unread}); err != nil {
				return err
			}
		}

		ptrs := make([]*whatsapp.MessageData, len(c.Messages))
		for i := range c.Messages {
			c.Messages[i].Chat = cmp.Or(c.Messages[i].Chat, c.Chat)
			ptrs[i] = &c.Messages[i]
		}
		if err := RememberInboundMedia(ctx, number.SessionID, c.Chat, ptrs); err != nil {
			return err
		}

		for _, m := range c.Messages {
			if err := storeMessage(ctx, number, m, false, at); err != nil {
				return err
			}
		}
	}

	return nil
}

func storeReceipt(ctx context.Context, number *models.WhatsappNumber, receipt whatsapp.ReceiptData) error {
	if receipt.Status == "read_self" {
		if receipt.Chat == "" {
			return nil
		}
		_, err := db.Table("whatsapp_chats").
			WhereEq("whatsapp_number_id", number.ID).
			WhereEq("chat_jid", receipt.Chat).
			Update(ctx, db.Values{"unread_count": 0})

		return err
	}

	if len(receipt.MessageIDs) == 0 {
		return nil
	}
	status := receipt.Status
	if status == "played" {
		status = models.MessageRead
	}

	messages, err := model.Query[models.WhatsappMessage]().
		WhereEq("whatsapp_number_id", number.ID).
		WhereEq("direction", models.MessageOut).
		WhereIn("message_id", receipt.MessageIDs).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, message := range messages {
		if !message.IsAhead(status) {
			continue
		}
		if err := model.Update(ctx, &message, db.Values{"status": status}); err != nil {
			return err
		}
	}

	return nil
}

func findChat(ctx context.Context, number *models.WhatsappNumber, jid string, isGroup bool, name string) (models.WhatsappChat, error) {
	values := db.Values{"is_group": isGroup || strings.HasSuffix(jid, "@g.us")}
	if name != "" {
		values["name"] = limit(name, 255)
	}
	chat, _, err := model.FirstOrCreate[models.WhatsappChat](ctx,
		db.Values{"whatsapp_number_id": number.ID, "chat_jid": jid},
		values,
	)
	if err != nil {
		return chat, err
	}
	if chat.Name == nil && name != "" {
		err = model.Update(ctx, &chat, db.Values{"name": limit(name, 255)})
	}

	return chat, err
}

func touchChat(ctx context.Context, chat models.WhatsappChat, message models.WhatsappMessage, live bool) error {
	values := db.Values{}
	if chat.LastMessageAt == nil || !message.SentAt.Before(*chat.LastMessageAt) {
		values["last_message_at"] = message.SentAt
		values["last_message_preview"] = preview(message.Body, message.Kind)
	}
	if live && message.Direction == models.MessageIn {
		values["unread_count"] = db.Raw("unread_count + 1")
	} else if live {
		values["unread_count"] = 0
	}
	if len(values) == 0 {
		return nil
	}

	return model.Update(ctx, &chat, values)
}

func chatName(m whatsapp.MessageData) string {
	if !m.IsGroup && !m.FromMe {
		return m.PushName
	}

	return ""
}

var mediaLabels = map[string]string{
	whatsapp.KindImage: "📷 Photo", whatsapp.KindVideo: "🎥 Video", whatsapp.KindAudio: "🎤 Audio", whatsapp.KindDocument: "📄 Document",
	whatsapp.KindSticker: "Sticker", whatsapp.KindLocation: "📍 Location", whatsapp.KindContact: "👤 Contact",
}

func preview(body, kind string) string {
	body = strings.Join(strings.Fields(body), " ")
	if label, ok := mediaLabels[kind]; ok {
		if body == "" {
			return label
		}
		body = label + " · " + body
	}

	return limit(body, 120)
}

func limit(text string, runes int) string {
	if utf8.RuneCountInString(text) <= runes {
		return text
	}

	return string([]rune(text)[:runes-1]) + "…"
}

func nullable(text string) any {
	if text == "" {
		return nil
	}

	return text
}

func nullableString(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

func timestamp(ctx context.Context, at time.Time) time.Time {
	if at.IsZero() {
		return date.Now(ctx)
	}

	return at.UTC()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// Keep fmt imported if needed for future errors.
var _ = fmt.Sprintf
