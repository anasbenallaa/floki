package models

import (
	"time"

	"go.laravel.com/date"
)

// Declaration is for a quarter of self-employed income that the user declared and paid for.
type Declaration struct {
	ID             int64 `json:"-"`
	OrganizationID int64 `json:"-"`
	Year           int   `json:"-"`
	Quarter        int   `json:"-"`
	// Revenue is what was declared, in cents. The income of the quarter may have changed since.
	Revenue    int64     `json:"revenue"`
	DeclaredOn date.Date `json:"declared_on"`
	// ProofPath and PaymentNoticePath are the papers from the website of the state: the declaration that was filed,
	// and the notice that it was paid.
	ProofPath         *string   `json:"proof_path"`
	PaymentNoticePath *string   `json:"payment_notice_path"`
	CreatedAt         time.Time `json:"-"`
	UpdatedAt         time.Time `json:"-"`

	Organization *Organization `json:"-" model:"belongs_to"`
}
