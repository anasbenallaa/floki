// Package wise reads the balance statements of a Wise account with a personal API token. It only ever reads.
package wise

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// DefaultURL is the address of Wise's API.
const DefaultURL = "https://api.wise.com"

var (
	ErrTokenRefused = errors.New("Wise refused the API token. Check that WISE_API_TOKEN is a token that's still active.")
	ErrSCARequired  = errors.New("Wise asks for strong customer authentication before it gives this statement to the token.")
	ErrForbidden    = errors.New("Wise doesn't let this API token read the statement.")
)

type Client struct {
	url   string
	token string
	// profileID is 0 to use the only business profile of the token.
	profileID int64
}

func NewClient(url, token string, profileID int64) *Client {
	if url == "" {
		url = DefaultURL
	}

	return &Client{url: strings.TrimRight(url, "/"), token: strings.TrimSpace(token), profileID: profileID}
}

func (c *Client) IsConnected() bool {
	return c.token != ""
}

// Balance is one currency of the Wise account.
type Balance struct {
	ID       int64  `json:"id"`
	Currency string `json:"currency"`
}

type Money struct {
	Value    float64 `json:"value"`
	Currency string  `json:"currency"`
}

// Statement is what happened to a balance in a period.
type Statement struct {
	Transactions []Line `json:"transactions"`
	EndBalance   *Money `json:"endOfStatementBalance"`
}

// Line is one movement of a balance. Amount is what it changed by, fees included, and is below zero for money that left.
type Line struct {
	Type      string    `json:"type"` // CREDIT or DEBIT
	Date      time.Time `json:"date"`
	Amount    Money     `json:"amount"`
	TotalFees Money     `json:"totalFees"`
	Details   Details   `json:"details"`
	Reference string    `json:"referenceNumber"`
}

type Details struct {
	Type             string `json:"type"`
	Description      string `json:"description"`
	SenderName       string `json:"senderName"`
	PaymentReference string `json:"paymentReference"`
	Recipient        *Party `json:"recipient"`
	Merchant         *Party `json:"merchant"`
}

type Party struct {
	Name string `json:"name"`
}

// ProfileID returns the configured profile, or the business one of the token.
func (c *Client) ProfileID(ctx context.Context) (int64, error) {
	if c.profileID != 0 {
		return c.profileID, nil
	}

	type profile struct {
		ID   int64  `json:"id"`
		Type string `json:"type"`
	}
	profiles, err := get[[]profile](ctx, c, "/v2/profiles", nil)
	if err != nil {
		return 0, err
	}

	var business []int64
	for _, profile := range profiles {
		if strings.EqualFold(profile.Type, "business") {
			business = append(business, profile.ID)
		}
	}
	if len(business) != 1 {
		return 0, fmt.Errorf("The Wise token has %d business profiles. Set WISE_PROFILE_ID to the one of the company.", len(business))
	}

	return business[0], nil
}

func (c *Client) Balances(ctx context.Context, profileID int64) ([]Balance, error) {
	return get[[]Balance](ctx, c, fmt.Sprintf("/v4/profiles/%d/balances", profileID), url.Values{"types": {"STANDARD"}})
}

func (c *Client) Statement(ctx context.Context, profileID int64, balance Balance, from, to time.Time) (Statement, error) {
	path := "/v1/profiles/" + strconv.FormatInt(profileID, 10) + "/balance-statements/" + strconv.FormatInt(balance.ID, 10) + "/statement.json"

	return get[Statement](ctx, c, path, url.Values{
		"currency":      {balance.Currency},
		"intervalStart": {from.UTC().Format("2006-01-02T15:04:05.000Z")},
		"intervalEnd":   {to.UTC().Format("2006-01-02T15:04:05.000Z")},
		"type":          {"COMPACT"},
	})
}

func get[T any](ctx context.Context, c *Client, path string, query url.Values) (result T, err error) {
	request := httpclient.BaseURL(c.url).Token(c.token).AcceptJSON().Timeout(30 * time.Second)
	if query != nil {
		request = request.Query(query)
	}

	res, err := request.Get(ctx, path)
	if err != nil {
		return result, fmt.Errorf("Wise isn't answering: %w", err)
	}

	switch {
	case res.Status == http.StatusUnauthorized:
		return result, ErrTokenRefused
	case res.Status == http.StatusForbidden && res.Header.Get("x-2fa-approval") != "":
		return result, ErrSCARequired
	case res.Status == http.StatusForbidden:
		return result, ErrForbidden
	}
	if err := res.EnsureSuccessful(); err != nil {
		return result, fmt.Errorf("Wise answered with an error: %w", err)
	}

	return res.JSON[T]()
}
