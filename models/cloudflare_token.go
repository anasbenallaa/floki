package models

import (
	"fmt"
	"time"

	"go.laravel.com/crypt"

	"app/cloudflare"
	"app/s3"
	"app/search"
)

// CloudflareToken is an API token of Cloudflare, which opens the R2 buckets of its accounts and their metrics.
type CloudflareToken struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"-"`
	Name   string `json:"name"`
	// Tag groups the buckets of the token in the sidebar, which go under the name of their account without one.
	Tag   *string                 `json:"tag"`
	Token crypt.Encrypted[string] `json:"-"`
	// TokenID is what Cloudflare names the token by, which R2 takes as an access key ID.
	TokenID string `json:"-"`
	// AccountID is the only account that the token opens here, for a token that isn't allowed to list its accounts.
	AccountID *string                  `json:"account_id"`
	Notes     *crypt.Encrypted[string] `json:"-"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

// SearchEntries has only what the vault lists while it's locked.
func (t CloudflareToken) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:    t.Name,
		Detail:   "Cloudflare token",
		Keywords: []string{"cloudflare", "r2", "api token", "bucket"},
		URL:      fmt.Sprintf("/vault/cloudflare-tokens/%d", t.ID),
	}
	if t.Tag != nil {
		entry.Keywords = append(entry.Keywords, *t.Tag)
	}

	return []search.Entry{entry}
}

func (t CloudflareToken) API() *cloudflare.Client {
	account := ""
	if t.AccountID != nil {
		account = *t.AccountID
	}

	return cloudflare.New(t.Token.Value, account)
}

// Opens reports whether the token opens an account here.
func (t CloudflareToken) Opens(account string) bool {
	return t.AccountID == nil || *t.AccountID == account
}

// Storage opens the R2 buckets of one of the token's accounts, in a jurisdiction or the default one.
func (t CloudflareToken) Storage(account, jurisdiction string) (*s3.Client, error) {
	return s3.New(cloudflare.Endpoint(account, jurisdiction), t.TokenID, cloudflare.SecretAccessKey(t.Token.Value))
}
