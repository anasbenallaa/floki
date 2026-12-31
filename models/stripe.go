package models

import "time"

// StripeSync is one Stripe webhook event that Floki handled.
type StripeSync struct {
	ID             int64
	OrganizationID int64
	EventID        string
	EventType      string
	// Report is a StripeReport in JSON.
	Report    string
	Failed    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (StripeSync) TableName() string {
	return "stripe_syncs"
}

// StripeImport is a Stripe object (balance transaction, charge, payout, or refund) that's in the books already,
// so that it's never added twice.
type StripeImport struct {
	ID             int64
	OrganizationID int64
	AccountID      int64
	ExternalID     string
	EventType      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (StripeImport) TableName() string {
	return "stripe_imports"
}

// StripeReport is what a Stripe webhook event did.
type StripeReport struct {
	EventType string `json:"eventType"`
	// Added counts the transactions, a fee included, and Drafts those of them that wait for a category.
	Added  int `json:"added"`
	Drafts int `json:"drafts"`
	// Skipped has items that weren't added and may need a look.
	Skipped []string `json:"skipped"`
	Error   string   `json:"error,omitempty"`
}
