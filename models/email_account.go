package models

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"

	"app/search"
)

// EmailProvider is the service that an email account sends with.
type EmailProvider string

const (
	SMTP   EmailProvider = "smtp"
	Resend EmailProvider = "resend"
	Brevo  EmailProvider = "brevo"
)

var EmailProviders = []EmailProvider{SMTP, Resend, Brevo}

func (p EmailProvider) Label() string {
	switch p {
	case Resend:
		return "Resend"
	case Brevo:
		return "Brevo"
	default:
		return "SMTP"
	}
}

// SMTPEncryption is how an SMTP server keeps the connection private.
type SMTPEncryption string

const (
	StartTLS     SMTPEncryption = "starttls"
	TLS          SMTPEncryption = "tls"
	NoEncryption SMTPEncryption = "none"
)

var SMTPEncryptions = []SMTPEncryption{StartTLS, TLS, NoEncryption}

// EmailAccount sends email with a provider: an SMTP server with its login, or an API key of Resend or Brevo.
type EmailAccount struct {
	ID       int64         `json:"id"`
	UserID   int64         `json:"-"`
	Name     string        `json:"name"`
	Provider EmailProvider `json:"provider"`
	// Host, Port, Encryption, Username and Password are for SMTP.
	Host       *string                  `json:"host"`
	Port       *int                     `json:"port"`
	Encryption *SMTPEncryption          `json:"encryption"`
	Username   *crypt.Encrypted[string] `json:"-"`
	Password   *crypt.Encrypted[string] `json:"-"`
	// APIKey is for Resend and Brevo, and Domain is the one that Resend sends from.
	APIKey    *crypt.Encrypted[string] `json:"-"`
	Domain    *string                  `json:"domain"`
	Notes     *crypt.Encrypted[string] `json:"-"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

// SearchEntries has only what the vault lists while it's locked.
func (a EmailAccount) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:    a.Name,
		Detail:   a.Provider.Label(),
		Keywords: []string{"email", "mail", strings.ToLower(a.Provider.Label())},
		URL:      fmt.Sprintf("/vault/email-accounts/%d", a.ID),
	}
	if a.Host != nil {
		entry.Detail += " · " + *a.Host
	}
	if a.Domain != nil {
		entry.Detail += " · " + *a.Domain
	}

	return []search.Entry{entry}
}
