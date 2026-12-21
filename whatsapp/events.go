package whatsapp

import (
	"context"
	"encoding/hex"
	"strings"
	"time"

	"go.laravel.com/str"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Event types emitted by the embedded WhatsApp engine.
const (
	EventSessionStatus = "session.status"
	EventMessage       = "message"
	EventHistorySync   = "history.sync"
	EventReceipt       = "receipt"
)

// Message kinds extracted from WhatsApp messages.
const (
	KindText     = "text"
	KindImage    = "image"
	KindVideo    = "video"
	KindDocument = "document"
	KindAudio    = "audio"
	KindSticker  = "sticker"
	KindLocation = "location"
	KindContact  = "contact"
	KindReaction = "reaction"
	KindEdit     = "edit"
	KindRevoke   = "revoke"
)

// HistoryBatchSize is the most messages one history.sync event carries; a bigger sync is split into several events.
const HistoryBatchSize = 200

// Event is one thing that happened to one session.
type Event struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Session    string    `json:"session"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// StatusData is the payload of an EventSessionStatus event.
type StatusData struct {
	Status      Status     `json:"status"`
	JID         string     `json:"jid,omitempty"`
	Phone       string     `json:"phone,omitempty"`
	PushName    string     `json:"push_name,omitempty"`
	Reason      string     `json:"reason,omitempty"`
	QR          string     `json:"qr,omitempty"`
	QRImage     string     `json:"qr_image,omitempty"`
	QRExpiresAt *time.Time `json:"qr_expires_at,omitempty"`
	PairCode    string     `json:"pair_code,omitempty"`
	// SaveJID / Unlink tell the async worker to persist device link changes without blocking whatsmeow's read loop.
	SaveJID string `json:"-"`
	Unlink  bool   `json:"-"`
}

// MessageData is one WhatsApp message, live or from history sync.
type MessageData struct {
	ID          string     `json:"id"`
	Chat        string     `json:"chat"`
	ChatPhone   string     `json:"chat_phone,omitempty"`
	Sender      string     `json:"sender"`
	SenderPhone string     `json:"sender_phone,omitempty"`
	PushName    string     `json:"push_name,omitempty"`
	FromMe      bool       `json:"from_me"`
	IsGroup     bool       `json:"is_group"`
	Timestamp   time.Time  `json:"timestamp"`
	Kind        string     `json:"kind"`
	Text        string     `json:"text"`
	Quoted      *Quoted    `json:"quoted,omitempty"`
	Media       *Media     `json:"media,omitempty"`
	TargetID    string     `json:"target_id,omitempty"`
	History     bool       `json:"history"`
	EditedAt    *time.Time `json:"edited_at,omitempty"`
}

// Quoted is the message a reply answers.
type Quoted struct {
	ID     string `json:"id"`
	Sender string `json:"sender,omitempty"`
	Text   string `json:"text,omitempty"`
	Kind   string `json:"kind,omitempty"`
}

// Media describes an inbound attachment. Ref holds the WhatsApp download keys until persisted in whatsapp_inbound_media.
type Media struct {
	MimeType     string `json:"mimetype,omitempty"`
	FileName     string `json:"file_name,omitempty"`
	Size         uint64 `json:"size,omitempty"`
	Seconds      uint32 `json:"seconds,omitempty"`
	PTT          bool   `json:"ptt,omitempty"`
	SHA256       string `json:"sha256,omitempty"`
	Downloadable bool   `json:"downloadable"`

	Ref *MediaRef `json:"-"`
}

// HistoryData is one batch of the history WhatsApp sends after pairing.
type HistoryData struct {
	SyncType      string                `json:"sync_type"`
	ChunkOrder    uint32                `json:"chunk_order"`
	Progress      uint32                `json:"progress"`
	Batch         int                   `json:"batch"`
	Batches       int                   `json:"batches"`
	Conversations []HistoryConversation `json:"conversations"`
}

type HistoryConversation struct {
	Chat          string        `json:"chat"`
	Name          string        `json:"name,omitempty"`
	UnreadCount   uint32        `json:"unread_count"`
	Archived      bool          `json:"archived"`
	Pinned        bool          `json:"pinned"`
	LastMessageAt *time.Time    `json:"last_message_at,omitempty"`
	Messages      []MessageData `json:"messages"`
}

// ReceiptData says messages were delivered or read.
type ReceiptData struct {
	Chat       string    `json:"chat"`
	Sender     string    `json:"sender"`
	MessageIDs []string  `json:"message_ids"`
	Status     string    `json:"status"`
	FromMe     bool      `json:"from_me"`
	Timestamp  time.Time `json:"timestamp"`
}

// handle runs on whatsmeow's read loop. It MUST NOT block on DB I/O or slow work; all persistence is dispatched
// asynchronously through eventsCh.
func (m *Manager) handle(sess *session, evt any) {
	switch e := evt.(type) {
	case *events.PairSuccess:
		jid := e.ID.ToNonAD().String()
		sess.mu.Lock()
		sess.qr, sess.pairCode = "", ""
		sess.status = StatusConnecting
		sess.mu.Unlock()
		snap := sess.snapshot()
		snap.JID = jid
		snap.Phone = e.ID.User
		m.publish(Event{Type: EventSessionStatus, Session: sess.id, Data: &StatusData{
			Status: StatusConnecting, JID: jid, Phone: e.ID.User, PushName: snap.PushName,
			Reason: "linked", SaveJID: jid,
		}})
	case *events.Connected:
		sess.setStatus(StatusConnected)
		m.publishStatus(sess, "")
	case *events.PushNameSetting:
		m.publishStatus(sess, "")
	case *events.Disconnected:
		sess.setStatus(StatusConnecting)
		m.publishStatusAs(sess, StatusDisconnected, "connection lost, reconnecting automatically")
	case *events.StreamReplaced:
		sess.fail(errStr("another client connected with the same session"))
		m.publishStatus(sess, "stream replaced")
	case *events.TemporaryBan:
		sess.fail(errStr("temporarily banned: " + e.String()))
		m.publishStatus(sess, "temporary ban: "+e.String())
	case *events.ConnectFailure:
		sess.fail(errStr("connect failure: " + e.Reason.String()))
		m.publishStatus(sess, "connect failure: "+e.Reason.String())
	case *events.LoggedOut:
		sess.setStatus(StatusLoggedOut)
		m.publish(Event{Type: EventSessionStatus, Session: sess.id, Data: &StatusData{
			Status: StatusLoggedOut, Reason: e.Reason.String(), Unlink: true,
		}})
	case *events.Message:
		if data, ok := sess.message(m.appCtx, e); ok {
			m.publish(Event{Type: EventMessage, Session: sess.id, Data: data})
		}
	case *events.Receipt:
		if data, ok := receipt(e); ok {
			m.publish(Event{Type: EventReceipt, Session: sess.id, Data: data})
		}
	case *events.HistorySync:
		// Parse and emit HistorySync batches off the whatsmeow read loop.
		syncData := e.Data
		m.asyncWorkers.Add(1)
		go func() {
			defer m.asyncWorkers.Done()
			for _, batch := range HistoryBatches(syncData, sess.parse(), HistoryBatchSize) {
				m.publish(Event{Type: EventHistorySync, Session: sess.id, Data: batch})
			}
		}()
	}
}

func (m *Manager) publishStatus(sess *session, reason string) {
	m.publishStatusAs(sess, "", reason)
}

func (m *Manager) publishStatusAs(sess *session, status Status, reason string) {
	snap := sess.snapshot()
	if status == "" {
		status = snap.Status
	}
	if reason == "" {
		reason = snap.Error
	}

	m.publish(Event{Type: EventSessionStatus, Session: sess.id, Data: &StatusData{
		Status: status, JID: snap.JID, Phone: snap.Phone, PushName: snap.PushName, Reason: reason,
		QR: snap.QR, QRImage: snap.QRImage, QRExpiresAt: snap.QRExpiresAt, PairCode: snap.PairCode,
	}})
}

func (m *Manager) publishGone(id string, status Status, reason string) {
	m.publish(Event{Type: EventSessionStatus, Session: id, Data: &StatusData{Status: status, Reason: reason}})
}

func (m *Manager) publish(event Event) {
	if event.ID == "" {
		event.ID = strings.ToLower(str.ULID())
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}

	m.mu.Lock()
	ch := m.eventsCh
	closed := m.closed
	m.mu.Unlock()
	if ch == nil || closed {
		return
	}

	select {
	case ch <- event:
	default:
		m.cfg.Log.Warnf("WhatsApp event buffer full; dropping %s event for session %s", event.Type, event.Session)
	}
}

func (m *Manager) runEventWorker() {
	defer close(m.eventsDone)

	for event := range m.eventsCh {
		if status, ok := event.Data.(*StatusData); ok {
			if status.SaveJID != "" {
				if err := m.cfg.Store.Save(m.appCtx, event.Session, status.SaveJID); err != nil {
					m.cfg.Log.Errorf("Saving session %s failed: %v", event.Session, err)
				}
			}
			if status.Unlink {
				if err := m.cfg.Store.Unlink(m.appCtx, event.Session); err != nil {
					m.cfg.Log.Errorf("Unlinking session %s failed: %v", event.Session, err)
				}
			}
		}

		m.mu.Lock()
		sink := m.cfg.Events
		m.mu.Unlock()
		if sink != nil {
			sink.Publish(m.appCtx, event)
		}
	}
}

// parser turns a stored web message of a chat into the event a live message would have produced.
type parser func(chat types.JID, msg *waWeb.WebMessageInfo) (*events.Message, error)

func (s *session) parse() parser {
	return func(chat types.JID, msg *waWeb.WebMessageInfo) (*events.Message, error) {
		return s.client.ParseWebMessage(chat, msg)
	}
}

func (s *session) message(ctx context.Context, e *events.Message) (*MessageData, bool) {
	data, ok := MessageFrom(e)
	if !ok {
		return nil, false
	}
	data.ChatPhone = s.phoneOf(ctx, e.Info.Chat, data.ChatPhone)
	data.SenderPhone = s.phoneOf(ctx, e.Info.Sender, data.SenderPhone)

	return data, true
}

func (s *session) phoneOf(ctx context.Context, jid types.JID, known string) string {
	if known != "" || jid.Server != types.HiddenUserServer || s.client.Store.LIDs == nil {
		return known
	}
	pn, err := s.client.Store.LIDs.GetPNForLID(ctx, jid.ToNonAD())
	if err != nil || pn.IsEmpty() {
		return ""
	}

	return pn.User
}

// MessageFrom maps a whatsmeow message to Floki's MessageData. Status broadcasts, newsletters and protocol noise are skipped.
func MessageFrom(e *events.Message) (*MessageData, bool) {
	chat := e.Info.Chat.ToNonAD()
	if chat.Server == types.BroadcastServer || chat.Server == types.NewsletterServer || chat.IsEmpty() {
		return nil, false
	}

	data := &MessageData{
		ID:        e.Info.ID,
		Chat:      chat.String(),
		ChatPhone: phoneOfJID(chat),
		Sender:    e.Info.Sender.ToNonAD().String(),
		PushName:  e.Info.PushName,
		FromMe:    e.Info.IsFromMe,
		IsGroup:   e.Info.IsGroup,
		Timestamp: e.Info.Timestamp.UTC(),
		History:   e.SourceWebMsg != nil,
	}
	data.SenderPhone = phoneOfJID(e.Info.Sender.ToNonAD())
	if data.SenderPhone == "" && e.Info.SenderAlt.Server == types.DefaultUserServer {
		data.SenderPhone = e.Info.SenderAlt.User
	}
	if data.ChatPhone == "" && !e.Info.IsGroup {
		switch {
		case !e.Info.IsFromMe && data.SenderPhone != "":
			data.ChatPhone = data.SenderPhone
		case e.Info.IsFromMe && e.Info.RecipientAlt.Server == types.DefaultUserServer:
			data.ChatPhone = e.Info.RecipientAlt.User
		}
	}

	msg := e.Message
	if pm := msg.GetProtocolMessage(); pm != nil {
		switch pm.GetType() {
		case waE2E.ProtocolMessage_REVOKE:
			data.Kind, data.TargetID = KindRevoke, pm.GetKey().GetID()
			return data, data.TargetID != ""
		case waE2E.ProtocolMessage_MESSAGE_EDIT:
			data.Kind, data.TargetID = KindEdit, pm.GetKey().GetID()
			data.Text, _, _ = content(pm.GetEditedMessage())
			edited := data.Timestamp
			data.EditedAt = &edited
			return data, data.TargetID != ""
		}
		return nil, false
	}
	if r := msg.GetReactionMessage(); r != nil {
		data.Kind, data.Text, data.TargetID = KindReaction, r.GetText(), r.GetKey().GetID()
		return data, data.TargetID != ""
	}

	var ctxInfo *waE2E.ContextInfo
	data.Text, data.Kind, ctxInfo = content(msg)
	if data.Kind == "" {
		return nil, false
	}
	data.Media = extractMedia(msg)
	if e.IsEdit {
		edited := data.Timestamp
		data.EditedAt = &edited
	}

	if ctxInfo.GetStanzaID() != "" {
		text, kind, _ := content(ctxInfo.GetQuotedMessage())
		data.Quoted = &Quoted{ID: ctxInfo.GetStanzaID(), Sender: ctxInfo.GetParticipant(), Text: text, Kind: kind}
	}

	return data, true
}

func content(msg *waE2E.Message) (string, string, *waE2E.ContextInfo) {
	switch {
	case msg == nil:
		return "", "", nil
	case msg.GetConversation() != "":
		return msg.GetConversation(), KindText, nil
	case msg.GetExtendedTextMessage() != nil:
		m := msg.GetExtendedTextMessage()
		return m.GetText(), KindText, m.GetContextInfo()
	case msg.GetImageMessage() != nil:
		m := msg.GetImageMessage()
		return m.GetCaption(), KindImage, m.GetContextInfo()
	case msg.GetVideoMessage() != nil:
		m := msg.GetVideoMessage()
		return m.GetCaption(), KindVideo, m.GetContextInfo()
	case msg.GetDocumentMessage() != nil:
		m := msg.GetDocumentMessage()
		return m.GetCaption(), KindDocument, m.GetContextInfo()
	case msg.GetAudioMessage() != nil:
		return "", KindAudio, msg.GetAudioMessage().GetContextInfo()
	case msg.GetStickerMessage() != nil:
		return "", KindSticker, msg.GetStickerMessage().GetContextInfo()
	case msg.GetLocationMessage() != nil:
		m := msg.GetLocationMessage()
		return m.GetName(), KindLocation, m.GetContextInfo()
	case msg.GetContactMessage() != nil:
		m := msg.GetContactMessage()
		return m.GetDisplayName(), KindContact, m.GetContextInfo()
	}

	return "", "", nil
}

type downloadable interface {
	GetMimetype() string
	GetFileLength() uint64
	GetDirectPath() string
	GetMediaKey() []byte
	GetFileSHA256() []byte
	GetFileEncSHA256() []byte
}

func extractMedia(msg *waE2E.Message) *Media {
	var (
		kind string
		m    downloadable
		out  = &Media{}
	)
	switch {
	case msg.GetImageMessage() != nil:
		kind, m = MediaImage, msg.GetImageMessage()
	case msg.GetVideoMessage() != nil:
		kind, m = MediaVideo, msg.GetVideoMessage()
		out.Seconds = msg.GetVideoMessage().GetSeconds()
	case msg.GetDocumentMessage() != nil:
		kind, m = MediaDocument, msg.GetDocumentMessage()
		out.FileName = msg.GetDocumentMessage().GetFileName()
	case msg.GetAudioMessage() != nil:
		kind, m = MediaAudio, msg.GetAudioMessage()
		out.Seconds, out.PTT = msg.GetAudioMessage().GetSeconds(), msg.GetAudioMessage().GetPTT()
	case msg.GetStickerMessage() != nil:
		kind, m = MediaSticker, msg.GetStickerMessage()
	default:
		return nil
	}

	out.MimeType, out.Size = m.GetMimetype(), m.GetFileLength()
	if sum := m.GetFileSHA256(); len(sum) == 32 {
		out.SHA256 = hex.EncodeToString(sum)
	}
	if strings.HasPrefix(m.GetDirectPath(), "/") && len(m.GetMediaKey()) > 0 {
		out.Ref = &MediaRef{
			Type: kind, MimeType: m.GetMimetype(), DirectPath: m.GetDirectPath(), MediaKey: m.GetMediaKey(),
			FileSHA256: m.GetFileSHA256(), FileEncSHA256: m.GetFileEncSHA256(), FileLength: m.GetFileLength(),
		}
	}

	return out
}

func phoneOfJID(jid types.JID) string {
	if jid.Server == types.DefaultUserServer {
		return jid.User
	}

	return ""
}

// HistoryBatches maps a history sync blob to history.sync events of at most size messages each.
func HistoryBatches(sync *waHistorySync.HistorySync, parse parser, size int) []*HistoryData {
	if sync == nil {
		return nil
	}

	var batches []*HistoryData
	current := &HistoryData{}
	count := 0
	flush := func() {
		if len(current.Conversations) > 0 {
			batches = append(batches, current)
		}
		current, count = &HistoryData{}, 0
	}

	for _, conv := range sync.GetConversations() {
		chat, err := types.ParseJID(conv.GetID())
		if err != nil || chat.Server == types.BroadcastServer || chat.Server == types.NewsletterServer {
			continue
		}

		entry := historyConversation(chat, conv)
		messages := conv.GetMessages()
		if len(messages) == 0 {
			current.Conversations = append(current.Conversations, entry)
			continue
		}

		for i := len(messages) - 1; i >= 0; i-- {
			evt, err := parse(chat, messages[i].GetMessage())
			if err != nil {
				continue
			}
			data, ok := MessageFrom(evt)
			if !ok {
				continue
			}
			data.History = true

			if count >= size {
				if len(entry.Messages) > 0 {
					current.Conversations = append(current.Conversations, entry)
				}
				flush()
				entry = historyConversation(chat, conv)
			}
			entry.Messages = append(entry.Messages, *data)
			count++
		}
		current.Conversations = append(current.Conversations, entry)
	}
	flush()

	for i, batch := range batches {
		batch.SyncType = sync.GetSyncType().String()
		batch.ChunkOrder = sync.GetChunkOrder()
		batch.Progress = sync.GetProgress()
		batch.Batch = i + 1
		batch.Batches = len(batches)
	}

	return batches
}

func historyConversation(chat types.JID, conv *waHistorySync.Conversation) HistoryConversation {
	name := conv.GetName()
	if name == "" {
		name = conv.GetDisplayName()
	}
	entry := HistoryConversation{
		Chat:        chat.ToNonAD().String(),
		Name:        name,
		UnreadCount: conv.GetUnreadCount(),
		Archived:    conv.GetArchived(),
		Pinned:      conv.GetPinned() > 0,
		Messages:    []MessageData{},
	}
	stamp := conv.GetConversationTimestamp()
	if last := conv.GetLastMsgTimestamp(); last > stamp {
		stamp = last
	}
	if stamp > 0 {
		at := time.Unix(int64(stamp), 0).UTC()
		entry.LastMessageAt = &at
	}

	return entry
}

func receipt(e *events.Receipt) (*ReceiptData, bool) {
	status := ""
	switch e.Type {
	case types.ReceiptTypeDelivered:
		status = "delivered"
	case types.ReceiptTypeRead:
		status = "read"
	case types.ReceiptTypeReadSelf:
		status = "read_self"
	case types.ReceiptTypePlayed:
		status = "played"
	default:
		return nil, false
	}

	return &ReceiptData{
		Chat:       e.Chat.ToNonAD().String(),
		Sender:     e.Sender.ToNonAD().String(),
		MessageIDs: e.MessageIDs,
		Status:     status,
		FromMe:     e.IsFromMe,
		Timestamp:  e.Timestamp.UTC(),
	}, true
}

type errStr string

func (e errStr) Error() string { return string(e) }
