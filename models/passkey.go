package models

import (
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/crypt"
)

type Passkey struct {
	ID           int64                                `json:"id"`
	UserID       int64                                `json:"-"`
	Name         string                               `json:"name"`
	CredentialID []byte                               `json:"-"`
	Credential   crypt.Encrypted[webauthn.Credential] `json:"-"`
	LastUsedAt   *time.Time                           `json:"last_used_at"`
	CreatedAt    time.Time                            `json:"created_at"`
	UpdatedAt    time.Time                            `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}
