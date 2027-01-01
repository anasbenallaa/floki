package models

import (
	"fmt"
	"time"

	"go.laravel.com/crypt"

	"app/search"
)

// Server holds SSH connection settings and write-only encrypted credentials in the vault.
type Server struct {
	ID                 int64                    `json:"id"`
	UserID             int64                    `json:"-"`
	Name               string                   `json:"name"`
	Tag                *string                  `json:"tag"`
	Host               string                   `json:"host"`
	Port               int64                    `json:"port"`
	Username           string                   `json:"username"`
	AuthType           string                   `json:"auth_type"`
	Password           *crypt.Encrypted[string] `json:"-"`
	PrivateKey         *crypt.Encrypted[string] `json:"-"`
	Passphrase         *crypt.Encrypted[string] `json:"-"`
	HostKeyFingerprint *string                  `json:"host_key_fingerprint"`
	HostKeyAlgorithm   *string                  `json:"host_key_algorithm"`
	HostKeyPinnedAt    *time.Time               `json:"host_key_pinned_at"`
	Notes              *crypt.Encrypted[string] `json:"-"`
	LastConnectedAt    *time.Time               `json:"last_connected_at"`
	CreatedAt          time.Time                `json:"created_at"`
	UpdatedAt          time.Time                `json:"updated_at"`

	User     *User           `json:"-" model:"belongs_to"`
	Sessions []ServerSession `json:"-" model:"has_many"`
}

// SearchEntries has only non-secret metadata shown while the vault is locked.
func (s Server) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:    s.Name,
		Detail:   fmt.Sprintf("%s@%s", s.Username, s.Host),
		Keywords: []string{"ssh", "server", "terminal", s.Host, s.Username},
		URL:      fmt.Sprintf("/vault/servers/%d", s.ID),
	}
	if s.Tag != nil {
		entry.Keywords = append(entry.Keywords, *s.Tag)
	}

	return []search.Entry{entry}
}

// ServerSession is an audit log entry for an SSH terminal connection attempt or session.
type ServerSession struct {
	ID              int64      `json:"id"`
	ServerID        int64      `json:"server_id"`
	UserID          int64      `json:"-"`
	RemoteIP        *string    `json:"remote_ip"`
	Status          string     `json:"status"`
	FailureReason   *string    `json:"failure_reason"`
	StartedAt       time.Time  `json:"started_at"`
	EndedAt         *time.Time `json:"ended_at"`
	DurationSeconds *int64     `json:"duration_seconds"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Server *Server `json:"-" model:"belongs_to"`
	User   *User   `json:"-" model:"belongs_to"`
}
