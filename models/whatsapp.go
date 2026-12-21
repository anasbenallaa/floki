package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// DefaultMinIntervalSeconds is the default spacing between outbound messages on a single WhatsApp number.
const DefaultMinIntervalSeconds = 15

// WhatsappClient is a system of the user, like a shop, that sends WhatsApp messages through Floki with its own API
// keys, from its own numbers.
type WhatsappClient struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    *User            `json:"-" model:"belongs_to"`
	Numbers []WhatsappNumber `json:"numbers,omitzero" model:"has_many,foreign_key=whatsapp_client_id"`
	APIKeys []WhatsappAPIKey `json:"-" model:"has_many,foreign_key=whatsapp_client_id"`
}

// Statuses of a WhatsApp number.
const (
	NumberPending      = "pending"
	NumberPairing      = "pairing"
	NumberConnecting   = "connecting"
	NumberConnected    = "connected"
	NumberDisconnected = "disconnected"
	NumberLoggedOut    = "logged_out"
)

// WhatsappNumber is a WhatsApp number of a client, linked directly through Floki's embedded whatsmeow engine.
type WhatsappNumber struct {
	ID               int64   `json:"id"`
	UserID           int64   `json:"-"`
	WhatsappClientID int64   `json:"client_id"`
	SessionID        string  `json:"session_id"`
	Name             string  `json:"name"`
	Status           string  `json:"status"`
	Phone            *string `json:"phone"`
	JID              *string `json:"-" db:"jid"`
	// DisplayName is the name that WhatsApp shows for the number.
	DisplayName *string    `json:"display_name"`
	QR          *string    `json:"-" db:"qr"`
	QRImage     *string    `json:"-" db:"qr_image"`
	QRExpiresAt *time.Time `json:"-" db:"qr_expires_at"`
	// PairCode is the code to type on the phone instead of scanning, while pairing by phone number.
	PairCode           *string    `json:"-"`
	StatusChangedAt    *time.Time `json:"-"`
	Error              *string    `json:"error"`
	LastSeenAt         *time.Time `json:"last_seen_at"`
	MinIntervalSeconds *int       `json:"-"`
	NextSendAt         *time.Time `json:"-"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	User           *User           `json:"-" model:"belongs_to"`
	WhatsappClient *WhatsappClient `json:"-" model:"belongs_to"`
	Chats          []WhatsappChat  `json:"-" model:"has_many,foreign_key=whatsapp_number_id"`
}

func (n WhatsappNumber) IsLinked() bool {
	return n.Status == NumberConnected || n.Status == NumberConnecting || n.Status == NumberDisconnected
}

// MinInterval returns the per-number pacing interval (default 15s).
func (n WhatsappNumber) MinInterval(fallbackSeconds int) time.Duration {
	if n.MinIntervalSeconds != nil && *n.MinIntervalSeconds >= 0 {
		return time.Duration(*n.MinIntervalSeconds) * time.Second
	}
	if fallbackSeconds >= 0 {
		return time.Duration(fallbackSeconds) * time.Second
	}

	return DefaultMinIntervalSeconds * time.Second
}

// WhatsappChat is a conversation of a number, with one person or a group.
type WhatsappChat struct {
	ID                 int64      `json:"id"`
	WhatsappNumberID   int64      `json:"-"`
	ChatJID            string     `json:"jid" db:"chat_jid"`
	Name               *string    `json:"name"`
	IsGroup            bool       `json:"is_group"`
	LastMessagePreview *string    `json:"last_message_preview"`
	LastMessageAt      *time.Time `json:"last_message_at"`
	UnreadCount        int        `json:"unread_count"`
	CreatedAt          time.Time  `json:"-"`
	UpdatedAt          time.Time  `json:"-"`

	WhatsappNumber *WhatsappNumber   `json:"-" model:"belongs_to"`
	Messages       []WhatsappMessage `json:"-" model:"has_many,foreign_key=whatsapp_chat_id"`
}

// Directions and statuses of a message.
const (
	MessageIn  = "in"
	MessageOut = "out"

	MessagePending   = "pending"
	MessageQueued    = "queued"
	MessageSent      = "sent"
	MessageDelivered = "delivered"
	MessageRead      = "read"
	MessageFailed    = "failed"
	MessageReceived  = "received"
)

// messageProgress orders the statuses of an outgoing message, which only ever move forward.
var messageProgress = map[string]int{
	MessagePending: 1, MessageQueued: 2, MessageSent: 3, MessageDelivered: 4, MessageRead: 5,
}

// IsAhead reports whether status is further along than the message got so far.
func (m WhatsappMessage) IsAhead(status string) bool {
	next, known := messageProgress[status]
	if !known {
		return status == MessageFailed && m.Status != MessageFailed && messageProgress[m.Status] < messageProgress[MessageSent]
	}

	return next > messageProgress[m.Status]
}

// WhatsappMessage is a message of a chat, written to the number or sent from it.
type WhatsappMessage struct {
	ID               int64                  `json:"id"`
	WhatsappNumberID int64                  `json:"-"`
	WhatsappChatID   int64                  `json:"-"`
	WhatsappClientID *int64                 `json:"-"`
	MessageID        *string                `json:"message_id"`
	Ref              *string                `json:"-"`
	WaslaID          *string                `json:"-"`
	Direction        string                 `json:"direction"`
	SenderJID        *string                `json:"-" db:"sender_jid"`
	SenderName       *string                `json:"sender_name"`
	Body             string                 `json:"body"`
	Kind             string                 `json:"kind"`
	Media            *db.JSON[MessageMedia] `json:"media"`
	OutgoingMedia    *json.RawMessage       `json:"-"`
	ScheduledAt      *time.Time             `json:"-"`
	Attempts         *int                   `json:"-"`
	SentAt           time.Time              `json:"sent_at"`
	Status           string                 `json:"status"`
	Error            *string                `json:"error"`
	// FailureReason is the machine-readable reason for a message that failed (session_logged_out, invalid_recipient...).
	FailureReason   *string `json:"failure_reason"`
	QuotedMessageID *string `json:"quoted_message_id"`
	QuotedSender    *string `json:"-"`
	QuotedPreview   *string `json:"quoted_preview"`
	// Reactions are the emojis on the message, by the JID of who reacted.
	Reactions *db.JSON[map[string]string] `json:"reactions"`
	// ReactionTimes is when each sender last reacted, or took their reaction back.
	ReactionTimes *db.JSON[map[string]time.Time] `json:"-"`
	EditedAt      *time.Time                     `json:"edited_at"`
	DeletedAt     *time.Time                     `json:"deleted_at"`
	// ReadAt is when Floki told WhatsApp that the owner read a message that came in.
	ReadAt    *time.Time `json:"read_at"`
	Raw       *string    `json:"-"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt time.Time  `json:"-"`

	WhatsappNumber *WhatsappNumber `json:"-" model:"belongs_to"`
	WhatsappChat   *WhatsappChat   `json:"-" model:"belongs_to"`
}

// MessageMedia describes a photo, video, voice note, document or sticker of a message.
type MessageMedia struct {
	Mimetype string `json:"mimetype,omitempty"`
	Size     int64  `json:"size,omitempty"`
	Seconds  int    `json:"seconds,omitempty"`
	FileName string `json:"file_name,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	PTT      bool   `json:"ptt,omitempty"`
	// Downloadable says that Floki kept the WhatsApp media keys to fetch and decrypt the file on demand.
	Downloadable bool   `json:"downloadable,omitempty"`
	DownloadPath string `json:"download_path,omitempty"`
}

// IsDownloadable is whether Floki can stream the file of the message from WhatsApp.
func (m WhatsappMessage) IsDownloadable() bool {
	return m.Media != nil && m.Media.V.Downloadable && m.MessageID != nil
}

// WhatsappInboundMedia holds WhatsApp's download/decryption keys for an inbound attachment (pruned after 90 days).
type WhatsappInboundMedia struct {
	ID            int64      `json:"id"`
	SessionID     string     `json:"session_id"`
	MessageID     string     `json:"message_id"`
	Chat          string     `json:"chat"`
	Type          string     `json:"type"`
	MimeType      *string    `json:"mimetype" db:"mimetype"`
	FileName      *string    `json:"file_name"`
	Size          int64      `json:"size"`
	DirectPath    string     `json:"-"`
	MediaKey      string     `json:"-"`
	FileSHA256    *string    `json:"-" db:"file_sha256"`
	FileEncSHA256 *string    `json:"-" db:"file_enc_sha256"`
	MessageAt     *time.Time `json:"message_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (WhatsappInboundMedia) TableName() string {
	return "whatsapp_inbound_media"
}

// WhatsappAPIKey lets a system of a client send messages from the client's numbers.
type WhatsappAPIKey struct {
	ID               int64      `json:"id"`
	WhatsappClientID int64      `json:"client_id"`
	Name             string     `json:"name"`
	Prefix           string     `json:"prefix"`
	Hash             string     `json:"-"`
	LastUsedAt       *time.Time `json:"last_used_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"-"`

	WhatsappClient *WhatsappClient `json:"-" model:"belongs_to"`
}

func (WhatsappAPIKey) TableName() string {
	return "whatsapp_api_keys"
}

// WhatsappPendingChange is a reaction, an edit or a delete that reached Floki before the message it's about.
type WhatsappPendingChange struct {
	ID               int64     `json:"id"`
	WhatsappNumberID int64     `json:"-"`
	TargetMessageID  string    `json:"-"`
	Kind             string    `json:"-"`
	Actor            string    `json:"-"`
	Body             *string   `json:"-"`
	OccurredAt       time.Time `json:"-"`
	CreatedAt        time.Time `json:"-"`
}
