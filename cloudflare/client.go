// Package cloudflare reads what an API token of Cloudflare opens: its accounts, their R2 buckets, and their metrics.
package cloudflare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/validation/rule"
)

// API is where Cloudflare answers for its REST and GraphQL APIs.
const API = "https://api.cloudflare.com/client/v4"

// Jurisdictions are where R2 keeps buckets that have to stay in a region: the default first, then the European Union.
var Jurisdictions = []string{"", "eu"}

// Error is an answer of Cloudflare that refused the token or the request, written for the user.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

type Client struct {
	token string
	// account is the only account to open, for a token that isn't allowed to list its accounts.
	account string
}

// New opens what a token opens: every account that it lists, or only the account given.
func New(token, account string) *Client {
	return &Client{token: token, account: account}
}

type Account struct {
	ID string `json:"id"`
	// Name is empty for the account that the client was given, as the token may not be allowed to read it.
	Name string `json:"name"`
}

// answer is the envelope of every answer of the API.
type answer[T any] struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Result     T `json:"result"`
	ResultInfo struct {
		TotalCount int    `json:"total_count"`
		Cursor     string `json:"cursor"`
	} `json:"result_info"`
}

func get[T any](ctx context.Context, c *Client, path string, headers map[string]string) (answer[T], error) {
	res, err := c.http().Headers(headers).Get(ctx, path)
	if err != nil {
		return answer[T]{}, err
	}

	got, err := res.JSON[answer[T]]()
	if err != nil || !got.Success {
		message := fmt.Sprintf("Cloudflare answered with an error (%d).", res.Status)
		if len(got.Errors) > 0 {
			message = sentence(got.Errors[0].Message)
		}

		return got, &Error{Status: res.Status, Message: message}
	}

	return got, nil
}

func (c *Client) http() *httpclient.Client {
	return httpclient.BaseURL(API).Token(c.token).AcceptJSON().Timeout(15 * time.Second)
}

// TokenID returns the ID of the token, which R2 takes as an access key ID.
func (c *Client) TokenID(ctx context.Context) (string, error) {
	type verified struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}

	found, err := get[verified](ctx, c, "/user/tokens/verify", nil)
	if err != nil {
		// A token that an account owns is verified through the account...
		accounts, accountsErr := c.Accounts(ctx)
		if accountsErr != nil {
			return "", err
		}
		for _, account := range accounts {
			if found, accountErr := get[verified](ctx, c, "/accounts/"+account.ID+"/tokens/verify", nil); accountErr == nil {
				return found.Result.ID, isActive(found.Result.Status)
			}
		}

		return "", err
	}

	return found.Result.ID, isActive(found.Result.Status)
}

func isActive(status string) error {
	if status != "active" {
		return &Error{Status: http.StatusForbidden, Message: "The token is " + status + "."}
	}

	return nil
}

// Accounts returns the accounts that the token opens, by name, or only the account that the client was given.
func (c *Client) Accounts(ctx context.Context) ([]Account, error) {
	if c.account != "" {
		return []Account{{ID: c.account}}, nil
	}

	accounts := []Account{}
	for page := 1; ; page++ {
		found, err := get[[]Account](ctx, c, "/accounts?per_page=50&direction=asc&page="+strconv.Itoa(page), nil)
		if err != nil {
			return nil, err
		}

		accounts = append(accounts, found.Result...)
		if len(found.Result) < 50 || len(accounts) >= found.ResultInfo.TotalCount {
			return accounts, nil
		}
	}
}

// Buckets returns the names of the R2 buckets of the account in the jurisdiction, or in the default one.
func (c *Client) Buckets(ctx context.Context, account, jurisdiction string) ([]string, error) {
	type buckets struct {
		Buckets []struct {
			Name string `json:"name"`
		} `json:"buckets"`
	}

	headers := map[string]string{"cf-r2-jurisdiction": "default"}
	if jurisdiction != "" {
		headers["cf-r2-jurisdiction"] = jurisdiction
	}

	names := []string{}
	cursor := ""
	for {
		query := url.Values{"per_page": {"1000"}, "order": {"name"}, "direction": {"asc"}}
		if cursor != "" {
			query.Set("cursor", cursor)
		}

		found, err := get[buckets](ctx, c, "/accounts/"+url.PathEscape(account)+"/r2/buckets?"+query.Encode(), headers)
		if err != nil {
			return nil, err
		}

		for _, bucket := range found.Result.Buckets {
			names = append(names, bucket.Name)
		}
		if found.ResultInfo.Cursor == "" || found.ResultInfo.Cursor == cursor || len(found.Result.Buckets) == 0 {
			return names, nil
		}
		cursor = found.ResultInfo.Cursor
	}
}

// sentence ends a message of Cloudflare with a period, whether it had one or not.
func sentence(message string) string {
	return strings.TrimSuffix(strings.TrimSpace(message), ".") + "."
}

// Endpoint is where R2 answers for the buckets of an account in a jurisdiction.
func Endpoint(account, jurisdiction string) string {
	if jurisdiction != "" {
		return fmt.Sprintf("https://%s.%s.r2.cloudflarestorage.com", account, jurisdiction)
	}

	return fmt.Sprintf("https://%s.r2.cloudflarestorage.com", account)
}

// SecretAccessKey is what R2 takes as the secret of a token: the SHA-256 of its value.
func SecretAccessKey(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// AccountIDRule checks an account ID as the dashboard shows it, in its address and on the overview of R2.
var AccountIDRule = rule.Message(rule.Regex(`^[0-9a-fA-F]{32}$`),
	"An account ID has 32 letters and digits, like the one after dash.cloudflare.com/ in the address of your dashboard.")

// AccountID is the account that a form gives, or nothing for every account of the token.
func AccountID(given *string) string {
	if given == nil {
		return ""
	}

	return strings.ToLower(*given)
}
