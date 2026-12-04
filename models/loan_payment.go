package models

import (
	"time"

	"go.laravel.com/date"
)

// LoanPayment pays back a loan, or a part of it.
type LoanPayment struct {
	ID     int64 `json:"id"`
	LoanID int64 `json:"-"`
	// Amount is in cents.
	Amount    int64     `json:"amount"`
	Date      date.Date `json:"date"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`

	Loan *Loan `json:"-" model:"belongs_to"`
}
