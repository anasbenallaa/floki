// Package stripe verifies Stripe webhooks and reads Stripe balance transactions with a restricted read-only key.
// It only ever reads from the Stripe API.
package stripe

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// DefaultURL is the address of Stripe's API.
const DefaultURL = "https://api.stripe.com"

// DefaultTolerance is how old or ahead a webhook timestamp may be before it is rejected.
const DefaultTolerance = 5 * time.Minute

var (
	ErrWebhookNotConfigured = errors.New("Stripe webhook isn't configured. Set STRIPE_WEBHOOK_SECRET.")
	ErrSignatureMissing     = errors.New("Missing Stripe-Signature header.")
	ErrSignatureInvalid     = errors.New("Invalid Stripe-Signature header.")
	ErrSignatureExpired     = errors.New("Stripe-Signature timestamp is outside the allowed tolerance.")
	ErrAPIKeyRefused        = errors.New("Stripe refused the API key. Check that STRIPE_API_KEY is a valid read-only restricted key.")
	ErrForbidden            = errors.New("Stripe doesn't let this API key read that resource.")
)

type Client struct {
	url           string
	apiKey        string
	webhookSecret string
}

func NewClient(apiURL, apiKey, webhookSecret string) *Client {
	if apiURL == "" {
		apiURL = DefaultURL
	}

	return &Client{
		url:           strings.TrimRight(apiURL, "/"),
		apiKey:        strings.TrimSpace(apiKey),
		webhookSecret: strings.TrimSpace(webhookSecret),
	}
}

// IsConnected reports whether the webhook signing secret is set.
func (c *Client) IsConnected() bool {
	return c != nil && c.webhookSecret != ""
}

// HasAPIKey reports whether the read-only API key is set.
func (c *Client) HasAPIKey() bool {
	return c != nil && c.apiKey != ""
}

// VerifySignature checks the Stripe-Signature header against the raw request body using HMAC-SHA256.
func (c *Client) VerifySignature(payload []byte, header string, now time.Time) error {
	if !c.IsConnected() {
		return ErrWebhookNotConfigured
	}

	return VerifySignature(payload, header, c.webhookSecret, now, DefaultTolerance)
}

// VerifySignature verifies a Stripe-Signature header against payload and secret with a timestamp tolerance.
func VerifySignature(payload []byte, header, secret string, now time.Time, tolerance time.Duration) error {
	if strings.TrimSpace(secret) == "" {
		return ErrWebhookNotConfigured
	}
	if strings.TrimSpace(header) == "" {
		return ErrSignatureMissing
	}

	var timestamp int64
	var hasTimestamp bool
	var signatures [][]byte

	for part := range strings.SplitSeq(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "t":
			parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil {
				return ErrSignatureInvalid
			}
			timestamp = parsed
			hasTimestamp = true
		case "v1":
			decoded, err := hex.DecodeString(strings.TrimSpace(value))
			if err != nil {
				continue
			}
			signatures = append(signatures, decoded)
		}
	}

	if !hasTimestamp || len(signatures) == 0 {
		return ErrSignatureInvalid
	}

	if tolerance > 0 {
		signedAt := time.Unix(timestamp, 0)
		diff := now.Sub(signedAt)
		if math.Abs(diff.Seconds()) > tolerance.Seconds() {
			return ErrSignatureExpired
		}
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte("."))
	mac.Write(payload)
	expected := mac.Sum(nil)

	for _, sig := range signatures {
		if hmac.Equal(expected, sig) {
			return nil
		}
	}

	return ErrSignatureInvalid
}

// Event is a Stripe webhook event envelope.
type Event struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Created int64     `json:"created"`
	Data    EventData `json:"data"`
}

type EventData struct {
	Object json.RawMessage `json:"object"`
}

// BalanceTransactionRef unmarshals either a Stripe balance transaction ID string ("txn_...") or an expanded object.
type BalanceTransactionRef struct {
	ID     string
	Object *BalanceTransaction
}

func (r *BalanceTransactionRef) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var id string
	if err := json.Unmarshal(data, &id); err == nil {
		r.ID = id
		r.Object = nil
		return nil
	}

	var obj BalanceTransaction
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	r.ID = obj.ID
	r.Object = &obj

	return nil
}

type BalanceTransaction struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Fee      int64  `json:"fee"`
	Net      int64  `json:"net"`
	Type     string `json:"type"`
	Created  int64  `json:"created"`
}

type BillingDetails struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Charge struct {
	ID                 string                `json:"id"`
	Amount             int64                 `json:"amount"`
	Currency           string                `json:"currency"`
	Created            int64                 `json:"created"`
	Description        string                `json:"description"`
	Customer           string                `json:"customer"`
	PaymentIntent      string                `json:"payment_intent"`
	Status             string                `json:"status"`
	Paid               bool                  `json:"paid"`
	BillingDetails     BillingDetails        `json:"billing_details"`
	BalanceTransaction BalanceTransactionRef `json:"balance_transaction"`
}

type Payout struct {
	ID                 string                `json:"id"`
	Amount             int64                 `json:"amount"`
	Currency           string                `json:"currency"`
	Created            int64                 `json:"created"`
	ArrivalDate        int64                 `json:"arrival_date"`
	Description        string                `json:"description"`
	Status             string                `json:"status"`
	BalanceTransaction BalanceTransactionRef `json:"balance_transaction"`
}

type Refund struct {
	ID                 string                `json:"id"`
	Amount             int64                 `json:"amount"`
	Currency           string                `json:"currency"`
	Created            int64                 `json:"created"`
	Charge             string                `json:"charge"`
	Reason             string                `json:"reason"`
	Status             string                `json:"status"`
	BalanceTransaction BalanceTransactionRef `json:"balance_transaction"`
}

type Customer struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (c *Client) BalanceTransaction(ctx context.Context, id string) (BalanceTransaction, error) {
	return get[BalanceTransaction](ctx, c, "/v1/balance_transactions/"+url.PathEscape(id), nil)
}

func (c *Client) Charge(ctx context.Context, id string) (Charge, error) {
	return get[Charge](ctx, c, "/v1/charges/"+url.PathEscape(id), url.Values{"expand[]": {"balance_transaction"}})
}

func (c *Client) Customer(ctx context.Context, id string) (Customer, error) {
	return get[Customer](ctx, c, "/v1/customers/"+url.PathEscape(id), nil)
}

func get[T any](ctx context.Context, c *Client, path string, query url.Values) (result T, err error) {
	if !c.HasAPIKey() {
		return result, errors.New("Stripe API key isn't set. Set STRIPE_API_KEY.")
	}

	request := httpclient.BaseURL(c.url).Token(c.apiKey).AcceptJSON().Timeout(30 * time.Second)
	if query != nil {
		request = request.Query(query)
	}

	res, err := request.Get(ctx, path)
	if err != nil {
		return result, fmt.Errorf("Stripe isn't answering: %w", err)
	}

	switch res.Status {
	case http.StatusUnauthorized:
		return result, ErrAPIKeyRefused
	case http.StatusForbidden:
		return result, ErrForbidden
	}
	if err := res.EnsureSuccessful(); err != nil {
		return result, fmt.Errorf("Stripe answered with an error: %w", err)
	}

	return res.JSON[T]()
}
