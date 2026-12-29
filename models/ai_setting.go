package models

import (
	"time"

	"go.laravel.com/crypt"
)

// AISetting is which model answers a user's assistant.
type AISetting struct {
	ID       int64   `json:"-"`
	UserID   int64   `json:"-"`
	Provider string  `json:"provider"`
	BaseURL  *string `json:"base_url"`
	Model    *string `json:"model"`
	// APIKey, AccessClientID and AccessClientSecret are encrypted, and never sent to the browser.
	APIKey             *crypt.Encrypted[string] `json:"-"`
	AccessClientID     *crypt.Encrypted[string] `json:"-"`
	AccessClientSecret *crypt.Encrypted[string] `json:"-"`
	// OpenAIAPIKey is the OpenAI key for voice (Whisper), encrypted and never sent to the browser.
	OpenaiAPIKey *crypt.Encrypted[string] `json:"-"`
	Fallback     bool                     `json:"fallback"`
	CreatedAt    time.Time                `json:"-"`
	UpdatedAt    time.Time                `json:"-"`

	User *User `json:"-" model:"belongs_to"`
}
