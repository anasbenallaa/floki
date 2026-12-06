package models

import (
	"fmt"
	"time"

	"go.laravel.com/crypt"

	"app/search"
)

// StorageKey opens buckets of storage that speaks S3, like Cloudflare R2.
type StorageKey struct {
	ID              int64                    `json:"id"`
	UserID          int64                    `json:"-"`
	Name            string                   `json:"name"`
	Endpoint        *string                  `json:"endpoint"`
	Bucket          *string                  `json:"bucket"`
	AccessKeyID     string                   `json:"access_key_id"`
	SecretAccessKey crypt.Encrypted[string]  `json:"-"`
	Notes           *crypt.Encrypted[string] `json:"-"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

// SearchEntries has only what the vault lists while it's locked.
func (k StorageKey) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:    k.Name,
		Detail:   "Storage key",
		Keywords: []string{"access key", "bucket", "s3"},
		URL:      fmt.Sprintf("/vault/storage-keys/%d", k.ID),
	}
	if k.Bucket != nil {
		entry.Detail = *k.Bucket
	}
	if k.Endpoint != nil {
		entry.Keywords = append(entry.Keywords, *k.Endpoint)
	}

	return []search.Entry{entry}
}
