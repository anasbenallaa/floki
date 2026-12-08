package wasla

import (
	"encoding/json"
	"time"
)

// Event types, as Wasla names them in the "type" of a webhook.
const (
	EventSessionStatus = "session.status"
	EventMessage       = "message"
	EventHistorySync   = "history.sync"
	EventReceipt       = "receipt"
	EventMessageSent   = "message.sent"
	EventMessageFailed = "message.failed"
)

// Event is one webhook of Wasla. Every event names the session it's about, and carries the payload of its type in
// Data. Wasla may deliver an event more than once (same ID) and out of order.
type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Session    string          `json:"session"`
	OccurredAt time.Time       `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

// Parse reads the body of a webhook.
func Parse(body []byte) (Event, error) {
	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return Event{}, err
	}

	return event, nil
}

// Decode reads the payload of an event into the type that goes with it.
func Decode[T any](event Event) (T, error) {
	var payload T
	if len(event.Data) == 0 || string(event.Data) == "null" {
		return payload, nil
	}

	err := json.Unmarshal(event.Data, &payload)

	return payload, err
}

// SessionStatus tells that a session's status changed: each new QR code while pairing, then connecting, connected,
// disconnected (with the reason) or logged out.
type SessionStatus struct {
	Status      string     `json:"status"`
	Reason      string     `json:"reason,omitempty"`
	JID         string     `json:"jid,omitempty"`
	Phone       string     `json:"phone,omitempty"`
	PushName    string     `json:"push_name,omitempty"`
	QR          string     `json:"qr,omitempty"`
	QRImage     string     `json:"qr_image,omitempty"`
	QRExpiresAt *time.Time `json:"qr_expires_at,omitempty"`
	PairCode    string     `json:"pair_code,omitempty"`
}

// Kinds of a message. A reaction, an edit or a revoke changes the message named by TargetID instead of being one.
const (
	KindText     = "text"
	KindImage    = "image"
	KindVideo    = "video"
	KindAudio    = "audio"
	KindDocument = "document"
	KindSticker  = "sticker"
	KindLocation = "location"
	KindContact  = "contact"
	KindReaction = "reaction"
	KindEdit     = "edit"
	KindRevoke   = "revoke"
)

// Message is a message of a chat, written to the number or sent from it by its owner (even from the phone).
type Message struct {
	ID string `json:"id"`
	// Chat is the JID of the conversation, and Sender the JID of who wrote the message.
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
	Media       *Media     `json:"media,omitempty"`
	Quoted      *Quote     `json:"quoted,omitempty"`
	TargetID    string     `json:"target_id,omitempty"`
	EditedAt    *time.Time `json:"edited_at,omitempty"`
	History     bool       `json:"history"`
}

// Media describes a photo, video, voice note, document or sticker. Wasla doesn't send the file with the event: when it
// kept what it needs to fetch it (Downloadable), the file streams from DownloadPath. Events of a Wasla without media
// downloads don't have the last four fields.
type Media struct {
	Mimetype     string `json:"mimetype,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Seconds      int    `json:"seconds,omitempty"`
	FileName     string `json:"file_name,omitempty"`
	SHA256       string `json:"sha256,omitempty"`
	PTT          bool   `json:"ptt,omitempty"`
	Downloadable bool   `json:"downloadable,omitempty"`
	DownloadPath string `json:"download_path,omitempty"`
}

// HistorySync is one batch of what WhatsApp sends after a number is linked: chats and their messages, oldest first.
type HistorySync struct {
	SyncType      string                `json:"sync_type"`
	ChunkOrder    int                   `json:"chunk_order"`
	Progress      int                   `json:"progress"`
	Batch         int                   `json:"batch"`
	Batches       int                   `json:"batches"`
	Conversations []HistoryConversation `json:"conversations"`
}

type HistoryConversation struct {
	Chat          string     `json:"chat"`
	Name          string     `json:"name,omitempty"`
	UnreadCount   int        `json:"unread_count"`
	Archived      bool       `json:"archived"`
	Pinned        bool       `json:"pinned"`
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	Messages      []Message  `json:"messages"`
}

// Receipt statuses. ReadSelf tells that the owner read the chat on another device.
const (
	ReceiptDelivered = "delivered"
	ReceiptRead      = "read"
	ReceiptPlayed    = "played"
	ReceiptReadSelf  = "read_self"
)

// Receipt tells that messages reached a phone or were read there.
type Receipt struct {
	Chat       string    `json:"chat,omitempty"`
	Sender     string    `json:"sender,omitempty"`
	MessageIDs []string  `json:"message_ids"`
	Status     string    `json:"status"`
	FromMe     bool      `json:"from_me"`
	Timestamp  time.Time `json:"timestamp"`
}
