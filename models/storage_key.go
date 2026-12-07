package models

import (
	"fmt"
	"time"

	"go.laravel.com/crypt"

	"app/s3"
	"app/search"
)

// StorageKey opens buckets of storage that speaks S3, like Cloudflare R2.
type StorageKey struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"-"`
	Name   string `json:"name"`
	// Tag groups the buckets of keys that share it, like the ones of one client.
	Tag             *string                  `json:"tag"`
	Endpoint        *string                  `json:"endpoint"`
	Bucket          *string                  `json:"bucket"`
	AccessKeyID     crypt.Encrypted[string]  `json:"-"`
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
	if k.Tag != nil {
		entry.Keywords = append(entry.Keywords, *k.Tag)
	}
	if k.Endpoint != nil {
		entry.Keywords = append(entry.Keywords, *k.Endpoint)
	}

	return []search.Entry{entry}
}

// Opens reports whether the key is for a bucket: its own, or any bucket for a key without one, which opens a whole account.
func (k StorageKey) Opens(bucket string) bool {
	if k.Bucket != nil {
		return *k.Bucket == bucket
	}

	return s3.IsBucketName(bucket)
}

func (k StorageKey) Client() (*s3.Client, error) {
	endpoint := ""
	if k.Endpoint != nil {
		endpoint = *k.Endpoint
	}

	return s3.New(endpoint, k.AccessKeyID.Value, k.SecretAccessKey.Value)
}
