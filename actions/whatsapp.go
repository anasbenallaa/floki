package actions

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/wasla"
)

// ErrUnknownReply is the answer to a reply to a message that the chat doesn't have.
var ErrUnknownReply = errors.New("the message to reply to isn't in this chat")

// NewSessionID names a new number for Wasla.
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

// SendMessage keeps a message from a number as pending, then asks Wasla to send it. When Wasla refuses it, the message
// is kept as failed and the error says why.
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

	now := date.Now(ctx)
	ref := "flk-" + randomHex(12)
	message := models.WhatsappMessage{
		WhatsappNumberID: number.ID,
		WhatsappChatID:   chat.ID,
		WhatsappClientID: out.ClientID,
		Ref:              &ref,
		Direction:        models.MessageOut,
		Body:             out.Text,
		Kind:             wasla.KindText,
		SentAt:           now,
		Status:           models.MessagePending,
	}
	request := wasla.Outgoing{To: out.ChatJID, Text: out.Text, Reference: ref}
	if out.Media != nil {
		message.Kind = out.Media.Type
		message.Media = &db.JSON[models.MessageMedia]{V: out.Media.record()}
		request.Text, request.Media = "", out.Media.request(out.Text)
	}
	if quoted != nil {
		message.QuotedMessageID = quoted.MessageID
		message.QuotedSender = quoted.SenderJID
		message.QuotedPreview = new(preview(quoted.Body, quoted.Kind))
		request.ReplyTo = &wasla.Quote{ID: *quoted.MessageID, Text: quoted.Body}
		// WhatsApp needs who wrote the quoted message: in groups the member, and for the number's own its JID.
		if quoted.SenderJID != nil {
			request.ReplyTo.Sender = *quoted.SenderJID
		} else if quoted.Direction == models.MessageOut && number.JID != nil {
			request.ReplyTo.Sender = *number.JID
		}
	}

	if err := model.Create(ctx, &message); err != nil {
		return models.WhatsappMessage{}, err
	}
	if err := touchChat(ctx, chat, message, true); err != nil {
		return message, err
	}

	sent, sendErr := services.From(ctx).Wasla.Send(ctx, number.SessionID, request)
	values := db.Values{"status": sentStatus(sent.Status)}
	if sendErr != nil {
		_, code, _ := Classify(sendErr)
		values = db.Values{"status": models.MessageFailed, "error": limit(sendError(sendErr), 255), "failure_reason": nullable(code)}
	} else {
		values["wasla_id"] = nullable(sent.ID)
		values["message_id"] = nullable(sent.WAMessageID)
		if sent.Status == models.MessageFailed {
			values["error"] = nullable(limit(cmp.Or(sent.Error, "WhatsApp didn't take the message."), 255))
			values["failure_reason"] = nullable(sent.Reason)
		}
		if message.Media != nil {
			values["media"] = db.NewJSON(mergeSentMedia(message.Media.V, sent))
		}
	}
	if err := model.Update(ctx, &message, values); err != nil {
		return message, err
	}
	if sent.WAMessageID != "" {
		if err := applyPendingChanges(ctx, number, sent.WAMessageID); err != nil {
			return message, err
		}
	}

	return message, sendErr
}

// sentStatus is Floki's status of a message that Wasla is sending: Wasla's "sending" is still queued for Floki.
func sentStatus(status string) string {
	switch status {
	case models.MessageSent, models.MessageDelivered, models.MessageRead, models.MessageFailed:
		return status
	}

	return models.MessageQueued
}

func sendError(err error) string {
	if errors.Is(err, wasla.ErrNotConfigured) {
		return "Floki isn't connected to Wasla: set WASLA_SECRET (and WASLA_URL)."
	}
	if declined, ok := errors.AsType[*wasla.Error](err); ok {
		if declined.Status == http.StatusConflict {
			_, _, message := Classify(err)

			return message
		}

		return declined.Error()
	}
	if unreachable, ok := errors.AsType[*wasla.Unreachable](err); ok {
		return unreachable.Error()
	}

	return "Wasla isn't answering."
}

// RefreshNumber asks Wasla how the pairing of a number is doing, and keeps what it says.
func RefreshNumber(ctx context.Context, number *models.WhatsappNumber) error {
	session, err := services.From(ctx).Wasla.Pairing(ctx, number.SessionID)
	if declined, ok := errors.AsType[*wasla.Error](err); ok && declined.Status == http.StatusNotFound {
		// Wasla forgot the session, as when its volume was lost: it has to be created and paired again.
		return applySession(ctx, number, wasla.Session{Status: wasla.StatusLoggedOut, Error: "Wasla doesn't know this number anymore."})
	}
	if err != nil {
		return err
	}

	return applySession(ctx, number, session)
}

// PairNumber makes sure that Wasla has the number's session, then starts linking it: with a QR code to scan, or with
// a code to type on the phone when phone is given.
func PairNumber(ctx context.Context, number *models.WhatsappNumber, phone string) error {
	client := services.From(ctx).Wasla
	if _, err := client.CreateSession(ctx, number.SessionID, 0); err != nil {
		return err
	}

	session, err := client.Pair(ctx, number.SessionID, phone)
	if err != nil {
		return err
	}

	return applySession(ctx, number, session)
}

// applySession keeps what Wasla answered just now, which is newer than any event before it.
func applySession(ctx context.Context, number *models.WhatsappNumber, session wasla.Session) error {
	return applyStatus(ctx, number, wasla.SessionStatus{
		Status:      session.Status,
		JID:         session.JID,
		Phone:       session.Phone,
		PushName:    session.PushName,
		Reason:      cmp.Or(session.Error, session.StatusReason),
		QR:          session.QR,
		QRImage:     session.QRImage,
		QRExpiresAt: session.QRExpiresAt,
		PairCode:    session.PairCode,
	}, date.Now(ctx))
}

// NumberStatus is Floki's name of the status of a session.
func NumberStatus(status string) string {
	switch status {
	case wasla.StatusQR:
		return models.NumberPairing
	case wasla.StatusNew, "":
		return models.NumberPending
	}

	return status
}

// applyStatus keeps the status of a number as of a time, unless a newer one is known already: Wasla may deliver
// status events late and out of order.
func applyStatus(ctx context.Context, number *models.WhatsappNumber, c wasla.SessionStatus, at time.Time) error {
	if number.StatusChangedAt != nil && at.Before(*number.StatusChangedAt) {
		return nil
	}

	status := NumberStatus(c.Status)
	values := db.Values{"status": status, "status_changed_at": at, "error": nullable(limit(c.Reason, 255))}
	if c.Phone != "" {
		values["phone"] = c.Phone
	}
	if c.JID != "" {
		values["jid"] = c.JID
	}
	if c.PushName != "" {
		values["display_name"] = c.PushName
	}
	if c.QRImage == "" && c.QR != "" {
		c.QRImage = wasla.QRImage(c.QR)
	}
	if status == models.NumberPairing {
		if c.QR != "" || c.QRImage != "" {
			values["qr"], values["qr_image"], values["qr_expires_at"] = nullable(c.QR), nullable(c.QRImage), c.QRExpiresAt
		}
		if c.PairCode != "" {
			values["pair_code"] = c.PairCode
		}
	} else {
		values["qr"], values["qr_image"], values["qr_expires_at"], values["pair_code"] = nil, nil, nil, nil
	}
	if status == models.NumberConnected {
		values["last_seen_at"] = at
	}

	return model.Update(ctx, number, values)
}

// HandleEvent keeps what a webhook of Wasla tells about one of the numbers. An event about a session that no number
// has is left alone, as the number may have been deleted.
func HandleEvent(ctx context.Context, event wasla.Event) error {
	number, err := model.Query[models.WhatsappNumber]().WhereEq("session_id", event.Session).First(ctx)
	if db.IsNotFound(err) {
		slog.WarnContext(ctx, "wasla event for a session that no number has: ignored", "event", event.Type,
			"event_id", event.ID, "session", event.Session)

		return nil
	}
	if err != nil {
		return err
	}

	at := event.OccurredAt
	if at.IsZero() {
		at = date.Now(ctx)
	}

	switch event.Type {
	case wasla.EventSessionStatus:
		status, err := wasla.Decode[wasla.SessionStatus](event)
		if err != nil || status.Status == "" {
			return err
		}

		return applyStatus(ctx, &number, status, at)
	case wasla.EventMessage:
		message, err := wasla.Decode[wasla.Message](event)
		if err != nil {
			return err
		}

		return db.Transaction(ctx, func(ctx context.Context) error {
			return storeMessage(ctx, &number, message, !message.History, at)
		})
	case wasla.EventHistorySync:
		history, err := wasla.Decode[wasla.HistorySync](event)
		if err != nil {
			return err
		}

		return db.Transaction(ctx, func(ctx context.Context) error {
			return storeHistory(ctx, &number, history, at)
		})
	case wasla.EventReceipt:
		receipt, err := wasla.Decode[wasla.Receipt](event)
		if err != nil {
			return err
		}

		return storeReceipt(ctx, &number, receipt)
	case wasla.EventMessageSent, wasla.EventMessageFailed:
		sent, err := wasla.Decode[wasla.Sent](event)
		if err != nil {
			return err
		}
		if event.Type == wasla.EventMessageFailed {
			sent.Status = models.MessageFailed
		}

		return storeSent(ctx, &number, sent)
	}

	return nil
}

// storeMessage keeps a message once, however often Wasla delivers it. A live message from someone else makes the
// chat unread, and one that the owner sent from the phone reads it. A reaction, an edit or a delete changes the
// message it's about instead.
func storeMessage(ctx context.Context, number *models.WhatsappNumber, m wasla.Message, live bool, at time.Time) error {
	if m.ID == "" || m.Chat == "" {
		return nil
	}

	switch m.Kind {
	case wasla.KindReaction, wasla.KindEdit, wasla.KindRevoke:
		return changeMessage(ctx, number, m, changeTime(m, at))
	}

	chat, err := findChat(ctx, number, m.Chat, m.IsGroup, chatName(m))
	if err != nil {
		return err
	}

	raw, _ := json.Marshal(m)
	kind := cmp.Or(m.Kind, wasla.KindText)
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
		message["quoted_preview"] = nullable(preview(m.Quoted.Text, cmp.Or(m.Quoted.Kind, wasla.KindText)))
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

// pendingChangeLifetime is how long Floki keeps a reaction, edit or delete that waits for its message.
const pendingChangeLifetime = 7 * 24 * time.Hour

// changeTime is when a reaction, edit or delete happened: the time WhatsApp gives it, or else when Wasla sent it.
func changeTime(m wasla.Message, at time.Time) time.Time {
	if m.Kind == wasla.KindEdit && m.EditedAt != nil {
		return m.EditedAt.UTC()
	}
	if !m.Timestamp.IsZero() {
		return m.Timestamp.UTC()
	}

	return at
}

// change is a reaction, an edit or a delete for everyone, about one message of a number.
type change struct {
	kind string
	// actor is who reacted, "me" for the number itself.
	actor      string
	body       string
	occurredAt time.Time
}

func changeOf(m wasla.Message, at time.Time) change {
	c := change{kind: m.Kind, body: m.Text, occurredAt: at}
	if m.Kind == wasla.KindReaction {
		c.actor = m.Sender
		if m.FromMe || c.actor == "" {
			c.actor = "me"
		}
	}

	return c
}

// changeMessage applies a reaction, an edit or a delete to the message of the number that it's about. When that
// message hasn't arrived yet, it waits for it.
func changeMessage(ctx context.Context, number *models.WhatsappNumber, m wasla.Message, at time.Time) error {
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

// keepPendingChange keeps a change until its message arrives. For each sender's reactions, and for the edits and the
// deletes, only the latest is kept.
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

// applyPendingChanges applies the changes that waited for a message of a number, oldest first, and forgets them.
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

// applyChanges applies reactions, edits and deletes to a message, in the order given. Each sender's reaction only
// moves forward in time, as does the text of an edit; a deleted message stays deleted, whatever edits come.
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
	// model.Update skips the values that the struct already has, so the struct only takes them once they're written.
	body, editedAt, deletedAt := target.Body, target.EditedAt, target.DeletedAt

	for _, c := range changes {
		switch c.kind {
		case wasla.KindReaction:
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
		case wasla.KindEdit:
			if deletedAt != nil || (editedAt != nil && c.occurredAt.Before(*editedAt)) {
				continue
			}
			body, editedAt = c.body, new(c.occurredAt)
			values["body"], values["edited_at"] = c.body, c.occurredAt
		case wasla.KindRevoke:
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

// storeHistory keeps a batch of the chats and messages that WhatsApp sends after linking; none of them counts as new.
func storeHistory(ctx context.Context, number *models.WhatsappNumber, history wasla.HistorySync, at time.Time) error {
	for _, c := range history.Conversations {
		if c.Chat == "" {
			continue
		}
		chat, err := findChat(ctx, number, c.Chat, false, c.Name)
		if err != nil {
			return err
		}
		if c.UnreadCount > 0 && chat.UnreadCount != c.UnreadCount {
			if err := model.Update(ctx, &chat, db.Values{"unread_count": c.UnreadCount}); err != nil {
				return err
			}
		}

		for _, m := range c.Messages {
			m.Chat = cmp.Or(m.Chat, c.Chat)
			if err := storeMessage(ctx, number, m, false, at); err != nil {
				return err
			}
		}
	}

	return nil
}

func storeReceipt(ctx context.Context, number *models.WhatsappNumber, receipt wasla.Receipt) error {
	// The owner read the chat on the phone or another device.
	if receipt.Status == wasla.ReceiptReadSelf {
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
	if status == wasla.ReceiptPlayed {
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

// storeSent keeps what came of a message that Floki asked Wasla to send, found by Floki's reference or Wasla's ID.
func storeSent(ctx context.Context, number *models.WhatsappNumber, sent wasla.Sent) error {
	if sent.Reference == "" && sent.ID == "" {
		return nil
	}

	query := model.Query[models.WhatsappMessage]().WhereEq("whatsapp_number_id", number.ID)
	if sent.Reference != "" {
		query = query.WhereEq("ref", sent.Reference)
	} else {
		query = query.WhereEq("wasla_id", sent.ID)
	}
	message, err := query.First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	values := db.Values{}
	if sent.ID != "" && message.WaslaID == nil {
		values["wasla_id"] = sent.ID
	}
	if sent.WAMessageID != "" && message.MessageID == nil {
		values["message_id"] = sent.WAMessageID
	}
	if status := sentStatus(sent.Status); message.IsAhead(status) {
		values["status"] = status
		if status == models.MessageFailed {
			values["error"] = nullable(limit(cmp.Or(sent.Error, "WhatsApp didn't take the message."), 255))
			values["failure_reason"] = nullable(sent.Reason)
		}
	}
	if message.Media != nil && sent.Media != nil {
		values["media"] = db.NewJSON(mergeSentMedia(message.Media.V, sent))
	}
	if len(values) > 0 {
		if err := model.Update(ctx, &message, values); err != nil {
			return err
		}
	}
	// Reactions, edits or deletes may have waited for WhatsApp's ID of the message.
	return applyPendingChanges(ctx, number, cmp.Or(sent.WAMessageID, deref(message.MessageID)))
}

func deref(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}

func findChat(ctx context.Context, number *models.WhatsappNumber, jid string, isGroup bool, name string) (models.WhatsappChat, error) {
	chat, _, err := model.FirstOrCreate[models.WhatsappChat](ctx,
		db.Values{"whatsapp_number_id": number.ID, "chat_jid": jid},
		db.Values{"is_group": isGroup || strings.HasSuffix(jid, "@g.us"), "name": nullable(limit(name, 255))},
	)
	if err != nil {
		return chat, err
	}
	if chat.Name == nil && name != "" {
		err = model.Update(ctx, &chat, db.Values{"name": limit(name, 255)})
	}

	return chat, err
}

// touchChat shows a message as the last one of its chat, when nothing later came before it.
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

// chatName is the name of a chat that a message tells: the person's who wrote it, outside groups.
func chatName(m wasla.Message) string {
	if !m.IsGroup && !m.FromMe {
		return m.PushName
	}

	return ""
}

// mediaLabels describe what Floki only knows the kind of, as Wasla doesn't download media.
var mediaLabels = map[string]string{
	wasla.KindImage: "📷 Photo", wasla.KindVideo: "🎥 Video", wasla.KindAudio: "🎤 Audio", wasla.KindDocument: "📄 Document",
	wasla.KindSticker: "Sticker", wasla.KindLocation: "📍 Location", wasla.KindContact: "👤 Contact",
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

func timestamp(ctx context.Context, at time.Time) time.Time {
	if at.IsZero() {
		return date.Now(ctx)
	}

	return at.UTC()
}
