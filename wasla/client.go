package wasla

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// ErrNotConfigured is the answer of a client without WASLA_URL or WASLA_SECRET.
var ErrNotConfigured = errors.New("wasla: WASLA_URL and WASLA_SECRET are not set")

// Error is an answer of Wasla that refused a request, written for the user.
type Error struct {
	Status  int
	Message string
	// Reason is why Wasla refused a signature ("signature: timestamp outside the tolerance"), when it says.
	Reason string
}

func (e *Error) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("%s (%s)", e.Message, e.Reason)
	}

	return e.Message
}

// Unreachable is a request that never got an answer from Wasla: its address doesn't resolve, nothing listens there,
// or it didn't answer in time.
type Unreachable struct {
	URL string
	Err error
}

func (e *Unreachable) Error() string {
	return fmt.Sprintf("Wasla isn't answering at %s: %v", e.URL, e.Err)
}

func (e *Unreachable) Unwrap() error { return e.Err }

// DefaultURL is Wasla's address on the private Docker network, when WASLA_URL doesn't say otherwise.
const DefaultURL = "http://wasla:8000"

// Client asks Wasla for what Floki needs, over the private network of the server, signing every request.
type Client struct {
	url    string
	secret string
}

func New(baseURL, secret string) *Client {
	if baseURL == "" {
		baseURL = DefaultURL
	}

	return &Client{url: strings.TrimRight(baseURL, "/"), secret: secret}
}

func (c *Client) IsConfigured() bool {
	return c != nil && c.url != "" && c.secret != ""
}

// Secret is what Wasla signs its webhooks with too.
func (c *Client) Secret() string {
	if c == nil {
		return ""
	}

	return c.secret
}

// Session statuses, as Wasla names them.
const (
	StatusNew          = "new"
	StatusQR           = "qr"
	StatusConnecting   = "connecting"
	StatusConnected    = "connected"
	StatusDisconnected = "disconnected"
	StatusLoggedOut    = "logged_out"
)

// Session is what Wasla knows about one number, with its pairing state when it comes from the pairing endpoints.
type Session struct {
	ID                 string     `json:"id"`
	Status             string     `json:"status"`
	StatusReason       string     `json:"status_reason,omitempty"`
	JID                string     `json:"jid,omitempty"`
	Phone              string     `json:"phone,omitempty"`
	PushName           string     `json:"push_name,omitempty"`
	MinIntervalSeconds int        `json:"min_interval_seconds,omitempty"`
	ConnectedAt        *time.Time `json:"connected_at,omitempty"`
	// QR is the text to show as a QR code while the session waits to be linked, and QRImage a data URL of it.
	QR          string     `json:"qr,omitempty"`
	QRImage     string     `json:"qr_image,omitempty"`
	QRExpiresAt *time.Time `json:"qr_expires_at,omitempty"`
	// PairCode is the code to type on the phone instead of scanning, when pairing was started with a phone number.
	PairCode string `json:"pair_code,omitempty"`
	Error    string `json:"error,omitempty"`
}

func sessionPath(session string) string {
	return "/sessions/" + url.PathEscape(session)
}

// CreateSession creates a session under Floki's ID, or returns the one that has it already.
func (c *Client) CreateSession(ctx context.Context, session string, minIntervalSeconds int) (Session, error) {
	payload := map[string]any{"id": session}
	if minIntervalSeconds > 0 {
		payload["min_interval_seconds"] = minIntervalSeconds
	}

	var found Session
	err := c.send(ctx, http.MethodPost, "/sessions", payload, &found)

	return found, err
}

// Session returns a session.
func (c *Client) Session(ctx context.Context, session string) (Session, error) {
	var found Session
	err := c.send(ctx, http.MethodGet, sessionPath(session), nil, &found)

	return found, err
}

// SetMinInterval changes the least time between two messages that a session sends.
func (c *Client) SetMinInterval(ctx context.Context, session string, seconds int) (Session, error) {
	var found Session
	err := c.send(ctx, http.MethodPatch, sessionPath(session), map[string]int{"min_interval_seconds": seconds}, &found)

	return found, err
}

// DeleteSession logs a number out of WhatsApp and forgets its session; a session that Wasla doesn't know is gone.
func (c *Client) DeleteSession(ctx context.Context, session string) error {
	return ignoreNotFound(c.send(ctx, http.MethodDelete, sessionPath(session), nil, nil))
}

// Pair starts linking a session: by QR code, or by a pairing code to type on the phone when phone is given. On a
// linked session it changes nothing.
func (c *Client) Pair(ctx context.Context, session, phone string) (Session, error) {
	payload := map[string]string{}
	if phone != "" {
		payload["phone"] = phone
	}

	var found Session
	err := c.send(ctx, http.MethodPost, sessionPath(session)+"/pairing", payload, &found)

	return found, err
}

// Pairing returns the live pairing state of a session: its current QR code, or its number once linked.
func (c *Client) Pairing(ctx context.Context, session string) (Session, error) {
	var found Session
	err := c.send(ctx, http.MethodGet, sessionPath(session)+"/pairing", nil, &found)

	return found, err
}

// Logout unlinks a number but keeps its session, ready to pair again.
func (c *Client) Logout(ctx context.Context, session string) error {
	return ignoreNotFound(c.send(ctx, http.MethodDelete, sessionPath(session)+"/pairing", nil, nil))
}

func ignoreNotFound(err error) error {
	if declined, ok := errors.AsType[*Error](err); ok && declined.Status == http.StatusNotFound {
		return nil
	}

	return err
}

// Outgoing is a text message for Wasla to queue.
type Outgoing struct {
	To   string `json:"to"`
	Text string `json:"text"`
	// Reference is Floki's name for the message, which Wasla repeats in message.sent and message.failed.
	Reference string `json:"reference,omitempty"`
	// ReplyTo quotes an earlier message of the chat.
	ReplyTo *Quote `json:"reply_to,omitempty"`
}

// Quote is a message that another one replies to: its WhatsApp ID, the JID of who wrote it, and its text.
type Quote struct {
	ID     string `json:"id"`
	Sender string `json:"sender,omitempty"`
	Text   string `json:"text,omitempty"`
	Kind   string `json:"kind,omitempty"`
}

// Sent is a message that Floki asked Wasla to send, as Wasla answers and reports it in message.sent/message.failed.
type Sent struct {
	ID          string     `json:"id"`
	Session     string     `json:"session"`
	Reference   string     `json:"reference,omitempty"`
	To          string     `json:"to"`
	Chat        string     `json:"chat,omitempty"`
	Text        string     `json:"text"`
	ReplyTo     *Quote     `json:"reply_to,omitempty"`
	Status      string     `json:"status"`
	WAMessageID string     `json:"wa_message_id,omitempty"`
	Error       string     `json:"error,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	SentAt      *time.Time `json:"sent_at,omitempty"`
}

// Send queues a message from a session. Wasla refuses it with a 409 when the number isn't linked.
func (c *Client) Send(ctx context.Context, session string, message Outgoing) (Sent, error) {
	var sent Sent
	err := c.send(ctx, http.MethodPost, sessionPath(session)+"/messages", message, &sent)
	if err == nil && sent.Status == "" {
		sent.Status = "queued"
	}

	return sent, err
}

// Sessions returns every session that Wasla has, which is how Floki sees that a number it knows isn't known to Wasla.
func (c *Client) Sessions(ctx context.Context) ([]Session, error) {
	var found []Session
	err := c.send(ctx, http.MethodGet, "/sessions", nil, &found)

	return found, err
}

// Message returns a message that Floki asked Wasla to send, by Wasla's ID.
func (c *Client) Message(ctx context.Context, session, id string) (Sent, error) {
	var sent Sent
	err := c.send(ctx, http.MethodGet, sessionPath(session)+"/messages/"+url.PathEscape(id), nil, &sent)

	return sent, err
}

func (c *Client) send(ctx context.Context, method, path string, payload, into any) error {
	if !c.IsConfigured() {
		return ErrNotConfigured
	}

	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = encoded
	}

	base, err := url.Parse(c.url)
	if err != nil {
		return fmt.Errorf("wasla: WASLA_URL: %w", err)
	}

	// The signature covers the path exactly as it goes on the request line, under the API's prefix.
	path = "/api/v1" + path
	target := strings.TrimRight(base.Path, "/") + path
	request := httpclient.BaseURL(c.url).
		AcceptJSON().
		Headers(Headers(c.secret, date.Now(ctx), method, target, body)).
		UserAgent("Floki/1").
		Timeout(20 * time.Second)
	if body != nil {
		request = request.Body(body, "application/json")
	}

	res, err := request.Send(ctx, method, path)
	if err != nil {
		slog.WarnContext(ctx, "wasla: request failed", "method", method, "url", c.url+path, "error", err)

		return &Unreachable{URL: c.url, Err: err}
	}
	if !res.Successful() {
		declined := refusal(res)
		slog.WarnContext(ctx, "wasla: request refused", "method", method, "url", c.url+path, "status", res.Status,
			"error", declined.Error(), "hint", hint(declined))

		return declined
	}
	if into == nil || len(res.Body) == 0 {
		return nil
	}

	return unwrap(res.Body, into)
}

// unwrap reads an answer, which Wasla wraps in {"data": ...}.
func unwrap(body []byte, into any) error {
	var wrapped struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapped); err == nil && len(wrapped.Data) > 0 && (wrapped.Data[0] == '{' || wrapped.Data[0] == '[') {
		body = wrapped.Data
	}

	return json.Unmarshal(body, into)
}

func refusal(res *httpclient.Response) *Error {
	var answer struct {
		Message string              `json:"message"`
		Reason  string              `json:"reason"`
		Errors  map[string][]string `json:"errors"`
	}
	_ = json.Unmarshal(res.Body, &answer)

	message := answer.Message
	for _, problems := range answer.Errors {
		if len(problems) > 0 {
			message = problems[0]
			break
		}
	}
	if message == "" {
		message = fmt.Sprintf("Wasla answered with an error (%d).", res.Status)
	}

	return &Error{Status: res.Status, Message: message, Reason: answer.Reason}
}

// Hint says what usually causes an answer of Wasla that Floki can't use, for the logs and the diagnostics page.
func hint(declined *Error) string {
	switch {
	case declined.Status == http.StatusUnauthorized && strings.Contains(declined.Reason, "timestamp"):
		return "the clocks of Floki's and Wasla's servers differ by more than 5 minutes: check `date -u` in both containers"
	case declined.Status == http.StatusUnauthorized && strings.Contains(declined.Reason, "does not match"):
		return "WASLA_SECRET isn't the same in Floki and in Wasla (or has stray spaces or quotes)"
	case declined.Status == http.StatusUnauthorized && strings.Contains(declined.Reason, "no secret"):
		return "Wasla has no WASLA_SECRET"
	case declined.Status == http.StatusUnauthorized:
		return "Wasla rejected the signature"
	case declined.Status == http.StatusNotFound:
		return "Wasla has no such route or session: WASLA_URL may point at something that isn't Wasla's headless API (an old Wasla, or another app)"
	case declined.Status == http.StatusBadRequest:
		return "the request was refused before Wasla's API saw it: WASLA_URL may point at another app"
	case declined.Status == http.StatusServiceUnavailable:
		return "Wasla's gateway process isn't up yet: read Wasla's logs"
	}

	return ""
}

// Hint is what usually causes this refusal.
func (e *Error) Hint() string { return hint(e) }
