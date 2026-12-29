package models

import "time"

// MobileDevice is a phone that was let into the API, with the hash of its token.
type MobileDevice struct {
	ID                  int64      `json:"id"`
	UserID              int64      `json:"-"`
	Name                string     `json:"name"`
	Hash                string     `json:"-"`
	PasswordFingerprint string     `json:"-"`
	IP                  string     `json:"ip"`
	LastUsedAt          time.Time  `json:"last_used_at"`
	ExpiresAt           time.Time  `json:"expires_at"`
	ElevatedUntil       *time.Time `json:"-"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"-"`
}

// MobileLogin is a device that gave the right password and waits for its user to approve it on the web.
type MobileLogin struct {
	ID                  int64      `json:"id"`
	UserID              int64      `json:"-"`
	Name                string     `json:"name"`
	Hash                string     `json:"-"`
	CodeHash            string     `json:"-"`
	PasswordFingerprint string     `json:"-"`
	IP                  string     `json:"ip"`
	Attempts            int        `json:"-"`
	ApprovedAt          *time.Time `json:"approved_at"`
	ExpiresAt           time.Time  `json:"expires_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"-"`
}

// MobileAudit records who tried to get into the API, and which devices came and went.
type MobileAudit struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"-"`
	Event     string    `json:"event"`
	Device    *string   `json:"device"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}
