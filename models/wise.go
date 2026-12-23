package models

import "time"

// WiseSync is one time that the statements of Wise were read.
type WiseSync struct {
	ID             int64
	OrganizationID int64
	// Report is a WiseReport in JSON.
	Report    string
	Failed    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (WiseSync) TableName() string {
	return "wise_syncs"
}

// WiseImport is a movement of a Wise balance that's in the books already, so that it's never added twice.
type WiseImport struct {
	ID             int64
	OrganizationID int64
	AccountID      int64
	Reference      string
	// Direction is in or out, as a refund has the reference of what it takes back.
	Direction string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (WiseImport) TableName() string {
	return "wise_imports"
}

// WiseReport is what a sync did.
type WiseReport struct {
	// Added counts the transactions, a fee included, and Drafts those of them that wait for a category.
	Added  int `json:"added"`
	Drafts int `json:"drafts"`
	// Skipped has the movements that weren't added and may need a look.
	Skipped  []string      `json:"skipped"`
	Balances []WiseBalance `json:"balances"`
	Error    string        `json:"error,omitempty"`
}

// WiseBalance compares what Wise holds with what the books say, in cents.
type WiseBalance struct {
	Account  string `json:"account"`
	Currency string `json:"currency"`
	Wise     int64  `json:"wise"`
	Floki    int64  `json:"floki"`
}
