package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"

	"app/search"
)

type LoanType string

const (
	Lent     LoanType = "lent"
	Borrowed LoanType = "borrowed"
)

var LoanTypes = []LoanType{Lent, Borrowed}

func (t LoanType) Label() string {
	if t == Borrowed {
		return "Debt"
	}

	return "Credit"
}

// Loan is money that the user lent to someone, or borrowed from them. It's personal, so it always belongs to the
// self-employed organization.
type Loan struct {
	ID             int64    `json:"id"`
	OrganizationID int64    `json:"-"`
	Type           LoanType `json:"type"`
	// Name is who the money was lent to, or borrowed from.
	Name string `json:"name"`
	// Amount is in cents, and stays the same when a part of it is paid back.
	Amount    int64      `json:"amount"`
	Date      date.Date  `json:"date"`
	DueOn     *date.Date `json:"due_on"`
	Note      *string    `json:"note"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
	Payments     []LoanPayment `json:"payments" model:"has_many"`
}

// Paid needs the payments to be loaded.
func (l Loan) Paid() int64 {
	var paid int64
	for _, payment := range l.Payments {
		paid += payment.Amount
	}

	return paid
}

// ExpensesIn has what the loan adds to the expenses of every month in a year, and needs the payments to be loaded.
// Lending costs money until it's paid back, while borrowing brings in money that paying back costs.
func (l Loan) ExpensesIn(year int) []int64 {
	months := make([]int64, 12)
	add := func(day date.Date, amount int64) {
		if l.Type == Borrowed {
			amount = -amount
		}
		if day.Year == year {
			months[day.Month-1] += amount
		}
	}

	add(l.Date, l.Amount)
	for _, payment := range l.Payments {
		add(payment.Date, -payment.Amount)
	}

	return months
}

func (l Loan) SearchEntries() []search.Entry {
	return []search.Entry{{
		Label:    l.Name,
		Detail:   l.Type.Label(),
		Keywords: []string{string(l.Type), text(l.Note)},
		URL:      fmt.Sprintf("/loans/%d", l.ID),
	}}
}
