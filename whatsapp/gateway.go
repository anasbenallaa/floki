// Package whatsapp embeds a whatsmeow WhatsApp client manager directly inside Floki.
// Each linked WhatsApp number runs as one companion device session backed by Postgres (sqlstore).
package whatsapp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"go.laravel.com/db"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

// Status mirrors models.Number* so snapshots and events speak Floki's statuses directly.
type Status string

const (
	StatusPending      Status = "pending"
	StatusPairing      Status = "pairing"
	StatusConnecting   Status = "connecting"
	StatusConnected    Status = "connected"
	StatusDisconnected Status = "disconnected"
	StatusLoggedOut    Status = "logged_out"
)

// Machine-readable error codes returned by Floki's WhatsApp API.
const (
	CodeNotLinked          = "session_not_linked"
	CodeNotConnected       = "session_not_connected"
	CodeMediaTooLarge      = "media_too_large"
	CodeUnsupportedType    = "unsupported_media_type"
	CodeInvalidMedia       = "invalid_media"
	CodeMediaNotFound      = "media_not_found"
	CodeMediaExpired       = "media_expired"
	CodeUploadFailed       = "media_upload_failed"
	CodeDownloadFailed     = "media_download_failed"
	CodeReadFailed         = "mark_read_failed"
	CodeGatewayUnavailable = "gateway_unavailable"
)

var (
	ErrNotFound         = errors.New("whatsapp: no such session")
	ErrNotLinked        = errors.New("whatsapp: session is not linked")
	ErrNotConnected     = errors.New("whatsapp: session is not connected")
	ErrInvalidPhone     = errors.New("whatsapp: recipient must be a phone number in international format or a WhatsApp JID")
	ErrEngineNotStarted = errors.New("whatsapp: embedded engine is not started yet")
)

// Snapshot describes the live state of one WhatsApp session in memory.
type Snapshot struct {
	ID          string     `json:"id"`
	Status      Status     `json:"status"`
	JID         string     `json:"jid,omitempty"`
	Phone       string     `json:"phone,omitempty"`
	PushName    string     `json:"push_name,omitempty"`
	QR          string     `json:"qr,omitempty"`
	QRImage     string     `json:"qr_image,omitempty"`
	QRExpiresAt *time.Time `json:"qr_expires_at,omitempty"`
	PairCode    string     `json:"pair_code,omitempty"`
	Error       string     `json:"error,omitempty"`
}

// Sent is what WhatsApp answered when a message went out.
type Sent struct {
	MessageID string    `json:"message_id"`
	Timestamp time.Time `json:"timestamp"`
	Chat      string    `json:"chat"`
}

// Outgoing is a message to send. To is a phone number or a chat JID (user, group or LID).
// Exactly one of Text and Media is set.
type Outgoing struct {
	To      string         `json:"to"`
	Text    string         `json:"text,omitempty"`
	Media   *OutgoingMedia `json:"media,omitempty"`
	ReplyTo *ReplyTo       `json:"reply_to,omitempty"`
}

// ReplyTo quotes an earlier message of the chat, like swiping to reply in WhatsApp.
type ReplyTo struct {
	ID     string `json:"id"`
	Sender string `json:"sender,omitempty"`
	Text   string `json:"text,omitempty"`
}

// StoredSession links a Floki whatsapp_numbers.session_id to its whatsmeow device JID.
type StoredSession struct {
	ID  string
	JID string
}

// Store persists the session -> device JID mapping in Floki's whatsapp_numbers table.
type Store interface {
	Sessions(ctx context.Context) ([]StoredSession, error)
	Save(ctx context.Context, id, jid string) error
	Unlink(ctx context.Context, id string) error
}

// Sink receives normalized events from the embedded engine asynchronously.
type Sink interface {
	Publish(ctx context.Context, event Event)
}

// Gateway is the interface used by Floki's actions and handlers; *Manager implements it in production and tests can
// swap in an in-memory stub without touching WhatsApp's network.
type Gateway interface {
	Start(ctx context.Context) error
	Close()
	IsRunning() bool
	RestoreError() error
	Pair(ctx context.Context, sessionID, phone string) (Snapshot, error)
	Snapshot(sessionID string) (Snapshot, error)
	List() []Snapshot
	Logout(ctx context.Context, sessionID string) error
	Send(ctx context.Context, sessionID string, out Outgoing) (Sent, error)
	Upload(ctx context.Context, sessionID, kind string, data []byte) (Uploaded, error)
	Download(ctx context.Context, sessionID string, ref MediaRef) ([]byte, error)
	MarkRead(ctx context.Context, sessionID, chat, sender string, ids []string) error
}

// Config configures the embedded WhatsApp manager.
type Config struct {
	Limits             Limits
	MinIntervalSeconds int
	Jitter             time.Duration
	ProxyURL           string
	LogLevel           string
	Store              Store
	Events             Sink
	Log                waLog.Logger
}

// Engine wraps the embedded Gateway alongside its media limits and pacing settings.
type Engine struct {
	Gateway            Gateway
	Limits             Limits
	MinIntervalSeconds int
	Jitter             time.Duration
}

// Manager holds one *whatsmeow.Client per linked WhatsApp number inside this process.
type Manager struct {
	cfg Config

	mu           sync.Mutex
	started      bool
	closed       bool
	restoreErr   error
	appCtx       context.Context
	cancelApp    context.CancelFunc
	container    *sqlstore.Container
	sessions     map[string]*session
	eventsCh     chan Event
	eventsDone   chan struct{}
	asyncWorkers sync.WaitGroup
}

type session struct {
	id string

	mu        sync.Mutex
	client    *whatsmeow.Client
	status    Status
	qr        string
	qrExpires time.Time
	pairCode  string
	lastError string
	stopQR    context.CancelFunc
}

func init() {
	store.SetOSInfo("Floki", [3]uint32{0, 1, 0})
}

// NewManager creates an embedded WhatsApp manager. Call Start(ctx) from the server process to initialize the Postgres
// device store and reconnect linked numbers.
func NewManager(cfg Config) *Manager {
	if cfg.Log == nil {
		level := cfg.LogLevel
		if level == "" {
			level = "WARN"
		}
		cfg.Log = waLog.Stdout("WhatsApp", level, false)
	}
	if cfg.Store == nil {
		cfg.Store = DBStore{}
	}

	return &Manager{
		cfg:      cfg,
		sessions: map[string]*session{},
	}
}

// SetSink wires the event sink after service construction (avoiding package cycles between services and actions).
func (m *Manager) SetSink(sink Sink) {
	m.mu.Lock()
	m.cfg.Events = sink
	m.mu.Unlock()
}

// Start initializes whatsmeow's Postgres sqlstore (retrying briefly for container startup races), starts the async
// event worker, and restores linked sessions. Calling Start more than once is a no-op once running.
func (m *Manager) Start(ctx context.Context) error {
	m.mu.Lock()
	if m.started || m.closed {
		err := m.restoreErr
		m.mu.Unlock()
		return err
	}

	appCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	m.appCtx = appCtx
	m.cancelApp = cancel
	m.eventsCh = make(chan Event, 512)
	m.eventsDone = make(chan struct{})
	m.mu.Unlock()

	sqlDB := db.From(ctx).Pool()
	container := sqlstore.NewWithDB(sqlDB, "postgres", m.cfg.Log.Sub("Store"))

	var upgradeErr error
	for attempt := range 10 {
		upgradeErr = container.Upgrade(ctx)
		if upgradeErr == nil {
			break
		}
		if ctx.Err() != nil {
			break
		}
		m.cfg.Log.Warnf("whatsmeow sqlstore upgrade attempt %d failed: %v", attempt+1, upgradeErr)
		select {
		case <-time.After(3 * time.Second):
		case <-ctx.Done():
			upgradeErr = ctx.Err()
		}
	}
	if upgradeErr != nil {
		cancel()
		m.mu.Lock()
		m.restoreErr = fmt.Errorf("whatsmeow store upgrade: %w", upgradeErr)
		m.mu.Unlock()
		return m.restoreErr
	}

	m.mu.Lock()
	m.container = container
	m.started = true
	m.restoreErr = nil
	m.mu.Unlock()

	go m.runEventWorker()

	if err := m.Restore(appCtx); err != nil {
		m.mu.Lock()
		m.restoreErr = err
		m.mu.Unlock()
		return err
	}

	return nil
}

// IsRunning reports whether Start completed and the manager has not been closed.
func (m *Manager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.started && !m.closed
}

// RestoreError returns the last error from Start/Restore, if any.
func (m *Manager) RestoreError() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.restoreErr
}

// Restore reconnects every whatsapp_number that has a stored JID. Numbers whose device keys are missing (for example,
// numbers previously linked in Wasla) are unlinked gracefully instead of failing startup.
func (m *Manager) Restore(ctx context.Context) error {
	stored, err := m.cfg.Store.Sessions(ctx)
	if err != nil {
		return fmt.Errorf("load whatsapp sessions: %w", err)
	}

	for _, s := range stored {
		jid, err := types.ParseJID(s.JID)
		if err != nil {
			m.cfg.Log.Warnf("Session %s has an invalid JID %q: %v", s.ID, s.JID, err)
			continue
		}

		device, err := m.container.GetDevice(ctx, jid)
		if err != nil {
			return fmt.Errorf("load device of %s: %w", s.ID, err)
		}
		if device == nil {
			m.cfg.Log.Warnf("Session %s has no whatsmeow device keys in Floki; marking unlinked for re-pairing", s.ID)
			if err := m.cfg.Store.Unlink(ctx, s.ID); err != nil {
				return err
			}
			m.publishGone(s.ID, StatusLoggedOut, "Device keys missing; scan the QR code to link this number again.")
			continue
		}

		sess := m.track(s.ID, device)
		sess.setStatus(StatusConnecting)
		if err := sess.client.Connect(); err != nil {
			sess.fail(err)
			m.cfg.Log.Errorf("Session %s failed to connect: %v", s.ID, err)
		}
	}

	return nil
}

// Pair starts linking a number by QR code, or by phone pairing code when phone is non-empty.
func (m *Manager) Pair(ctx context.Context, id, phone string) (Snapshot, error) {
	if !m.IsRunning() {
		if err := m.Start(ctx); err != nil {
			return Snapshot{}, fmt.Errorf("%w: %v", ErrEngineNotStarted, err)
		}
	}

	m.mu.Lock()
	existing := m.sessions[id]
	container := m.container
	m.mu.Unlock()

	if container == nil {
		return Snapshot{}, ErrEngineNotStarted
	}

	if existing != nil {
		existing.mu.Lock()
		linked := existing.client.Store.ID != nil
		pairing := existing.status == StatusPairing && phone == "" && existing.pairCode == ""
		existing.mu.Unlock()

		if linked || pairing {
			return existing.snapshot(), nil
		}

		m.forget(id)
	}

	sess := m.track(id, container.NewDevice())

	qrCtx, stop := context.WithCancel(m.appCtx)
	qrs, err := sess.client.GetQRChannel(qrCtx)
	if err != nil {
		stop()
		m.forget(id)
		return Snapshot{}, fmt.Errorf("open QR channel: %w", err)
	}

	sess.mu.Lock()
	sess.status = StatusPairing
	sess.stopQR = stop
	sess.mu.Unlock()

	if err := sess.client.Connect(); err != nil {
		stop()
		m.forget(id)
		return Snapshot{}, fmt.Errorf("connect: %w", err)
	}

	first := make(chan struct{})
	go m.watchQR(sess, qrs, first)

	select {
	case <-first:
	case <-time.After(15 * time.Second):
		return sess.snapshot(), nil
	case <-ctx.Done():
		return sess.snapshot(), nil
	}

	if phone != "" {
		code, err := sess.client.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
		if err != nil {
			sess.fail(err)
			return sess.snapshot(), fmt.Errorf("request pairing code: %w", err)
		}

		sess.mu.Lock()
		sess.pairCode = code
		sess.mu.Unlock()
		m.publishStatus(sess, "")
	}

	return sess.snapshot(), nil
}

// Snapshot reports one session's live state.
func (m *Manager) Snapshot(id string) (Snapshot, error) {
	m.mu.Lock()
	sess := m.sessions[id]
	m.mu.Unlock()

	if sess == nil {
		return Snapshot{}, ErrNotFound
	}

	return sess.snapshot(), nil
}

// List reports every session currently held in memory.
func (m *Manager) List() []Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	list := make([]Snapshot, 0, len(m.sessions))
	for _, sess := range m.sessions {
		list = append(list, sess.snapshot())
	}

	return list
}

// Logout unlinks the session's device from WhatsApp and forgets its keys.
func (m *Manager) Logout(ctx context.Context, id string) error {
	m.mu.Lock()
	sess := m.sessions[id]
	m.mu.Unlock()

	if sess == nil {
		return m.cfg.Store.Unlink(ctx, id)
	}

	loggedOut := false
	if sess.client.Store.ID != nil && sess.client.IsConnected() {
		if err := sess.client.Logout(ctx); err != nil {
			m.cfg.Log.Warnf("Logging %s out failed, deleting its device locally: %v", id, err)
		} else {
			loggedOut = true
		}
	}

	if !loggedOut && sess.client.Store.ID != nil {
		if err := sess.client.Store.Delete(ctx); err != nil {
			return fmt.Errorf("delete device: %w", err)
		}
	}

	m.forget(id)
	if err := m.cfg.Store.Unlink(ctx, id); err != nil {
		return err
	}
	m.publishGone(id, StatusLoggedOut, "logged out")

	return nil
}

// Send sends a text or uploaded media message from the session, quoting an earlier message when ReplyTo is set.
func (m *Manager) Send(ctx context.Context, id string, out Outgoing) (Sent, error) {
	sess, err := m.connected(id)
	if err != nil {
		return Sent{}, err
	}

	jid, err := RecipientJID(out.To)
	if err != nil {
		return Sent{}, err
	}

	msg, err := BuildMessage(out)
	if err != nil {
		return Sent{}, err
	}

	res, err := sess.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return Sent{}, fmt.Errorf("send: %w", err)
	}

	return Sent{MessageID: res.ID, Timestamp: res.Timestamp, Chat: jid.String()}, nil
}

// BuildMessage turns an outgoing message into the WhatsApp protobuf message.
func BuildMessage(out Outgoing) (*waE2E.Message, error) {
	var info *waE2E.ContextInfo
	if out.ReplyTo != nil && out.ReplyTo.ID != "" {
		info = &waE2E.ContextInfo{
			StanzaID:      proto.String(out.ReplyTo.ID),
			QuotedMessage: &waE2E.Message{Conversation: proto.String(out.ReplyTo.Text)},
		}
		if out.ReplyTo.Sender != "" {
			sender, err := types.ParseJID(out.ReplyTo.Sender)
			if err != nil {
				return nil, fmt.Errorf("%w: reply_to.sender", ErrInvalidPhone)
			}
			info.Participant = proto.String(sender.ToNonAD().String())
		}
	}

	if out.Media != nil {
		return mediaMessage(out.Media, info)
	}
	if info == nil {
		return &waE2E.Message{Conversation: proto.String(out.Text)}, nil
	}

	return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text:        proto.String(out.Text),
		ContextInfo: info,
	}}, nil
}

// Close cancels QR goroutines, disconnects every active WhatsApp session cleanly without logging out, and drains
// queued events before returning.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	sessions := make([]*session, 0, len(m.sessions))
	for _, sess := range m.sessions {
		sessions = append(sessions, sess)
	}
	m.sessions = map[string]*session{}
	eventsCh := m.eventsCh
	eventsDone := m.eventsDone
	cancelApp := m.cancelApp
	m.mu.Unlock()

	for _, sess := range sessions {
		sess.mu.Lock()
		if sess.stopQR != nil {
			sess.stopQR()
			sess.stopQR = nil
		}
		sess.mu.Unlock()
		sess.client.Disconnect()
	}

	m.asyncWorkers.Wait()
	if eventsCh != nil {
		close(eventsCh)
		select {
		case <-eventsDone:
		case <-time.After(5 * time.Second):
		}
	}
	if cancelApp != nil {
		cancelApp()
	}
}

// RecipientJID turns a phone number such as "+212 600-000000", or a chat JID (user, LID or group), into the JID to send to.
func RecipientJID(phone string) (types.JID, error) {
	if strings.Contains(phone, "@") {
		jid, err := types.ParseJID(strings.TrimSpace(phone))
		if err != nil || jid.User == "" {
			return types.JID{}, ErrInvalidPhone
		}
		switch jid.Server {
		case types.DefaultUserServer, types.HiddenUserServer, types.GroupServer:
			return jid.ToNonAD(), nil
		}

		return types.JID{}, ErrInvalidPhone
	}

	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		if r == '+' || r == ' ' || r == '-' || r == '(' || r == ')' || r == '.' {
			return -1
		}

		return 'x'
	}, phone)

	if len(digits) < 8 || len(digits) > 15 || strings.ContainsRune(digits, 'x') || strings.HasPrefix(digits, "0") {
		return types.JID{}, ErrInvalidPhone
	}

	return types.NewJID(digits, types.DefaultUserServer), nil
}

func (m *Manager) track(id string, device *store.Device) *session {
	client := whatsmeow.NewClient(device, m.cfg.Log.Sub(id))
	client.EnableAutoReconnect = true
	if m.cfg.ProxyURL != "" {
		if err := client.SetProxyAddress(m.cfg.ProxyURL); err != nil {
			m.cfg.Log.Errorf("Session %s invalid proxy %q: %v", id, m.cfg.ProxyURL, err)
		}
	}

	sess := &session{id: id, client: client, status: StatusDisconnected}
	client.AddEventHandler(func(evt any) { m.handle(sess, evt) })

	m.mu.Lock()
	m.sessions[id] = sess
	m.mu.Unlock()

	return sess
}

func (m *Manager) forget(id string) {
	m.mu.Lock()
	sess := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()

	if sess == nil {
		return
	}

	sess.mu.Lock()
	if sess.stopQR != nil {
		sess.stopQR()
		sess.stopQR = nil
	}
	sess.mu.Unlock()
	sess.client.Disconnect()
}

func (m *Manager) watchQR(sess *session, qrs <-chan whatsmeow.QRChannelItem, first chan<- struct{}) {
	signalled := false
	signal := func() {
		if !signalled {
			signalled = true
			close(first)
		}
	}
	defer signal()

	for item := range qrs {
		switch {
		case item.Event == whatsmeow.QRChannelEventCode:
			sess.mu.Lock()
			sess.qr = item.Code
			sess.qrExpires = time.Now().Add(item.Timeout)
			sess.mu.Unlock()
			signal()
			m.publishStatus(sess, "")
		case item.Event == whatsmeow.QRChannelSuccess.Event:
			sess.mu.Lock()
			sess.qr, sess.pairCode = "", ""
			sess.status = StatusConnecting
			sess.mu.Unlock()
		case item.Event == whatsmeow.QRChannelTimeout.Event:
			sess.fail(errors.New("the QR code expired before it was scanned; start pairing again"))
			m.publishStatus(sess, "pairing timed out")
		case item.Event == whatsmeow.QRChannelEventError:
			sess.fail(item.Error)
			m.publishStatus(sess, item.Error.Error())
		case item.Event == whatsmeow.QRChannelEventPasskeyRequest, item.Event == whatsmeow.QRChannelEventPasskeyResponse:
		default:
			sess.fail(fmt.Errorf("pairing failed: %s", item.Event))
			m.publishStatus(sess, "pairing failed: "+item.Event)
		}
	}
}

func (s *session) snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	snap := Snapshot{ID: s.id, Status: s.status, Error: s.lastError, PairCode: s.pairCode}
	if s.client.Store.ID != nil {
		snap.JID = s.client.Store.ID.ToNonAD().String()
		snap.Phone = s.client.Store.ID.User
		snap.PushName = s.client.Store.PushName
	}

	if s.status == StatusPairing && s.qr != "" {
		snap.QR = s.qr
		snap.QRImage = QRImage(s.qr)
		expires := s.qrExpires
		snap.QRExpiresAt = &expires
	}

	return snap
}

func (s *session) setStatus(status Status) {
	s.mu.Lock()
	s.status = status
	if status == StatusConnected {
		s.lastError = ""
	}
	s.mu.Unlock()
}

func (s *session) fail(err error) {
	s.mu.Lock()
	s.status = StatusDisconnected
	s.qr = ""
	s.lastError = err.Error()
	s.mu.Unlock()
}

// QRImage turns a WhatsApp QR code string into a PNG data URL.
func QRImage(content string) string {
	if content == "" {
		return ""
	}
	png, err := qrcode.Encode(content, qrcode.Medium, 320)
	if err != nil {
		return ""
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}
