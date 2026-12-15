package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"

	"app/search"
)

// FirstYear is when the user started to keep their books here.
const FirstYear = 2026

// Income is money that a client paid, which belongs to the day it arrived. Only self-employed income is kept for now.
type Income struct {
	ID             int64  `json:"id"`
	OrganizationID int64  `json:"-"`
	ClientID       *int64 `json:"client_id"`
	// ClientName is only for someone who isn't saved as a client.
	ClientName *string `json:"client_name"`
	// Amount is in cents.
	Amount     int64     `json:"amount"`
	ReceivedOn date.Date `json:"received_on"`
	// Note is what the client paid for, as the invoice says it.
	Note *string `json:"note"`
	// ForeignCurrency and ForeignAmount are for a client who pays in euros, like the ones in France. Amount stays at
	// zero until the bank credits the dirhams, which ConvertedOn says the day of: that's the day that the income
	// counts on, and the dirhams in Amount are what counts.
	ForeignCurrency *string    `json:"foreign_currency"`
	ForeignAmount   *int64     `json:"foreign_amount"`
	ConvertedOn     *date.Date `json:"converted_on"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
	Client       *Client       `json:"-" model:"belongs_to"`
	Invoice      *Invoice      `json:"-" model:"has_one"`
}

// IsForeign is true for income that was paid in euros.
func (i Income) IsForeign() bool {
	return i.ForeignAmount != nil
}

// IsPending is income in euros that the bank hasn't credited yet, which isn't in any total of dirhams.
func (i Income) IsPending() bool {
	return i.IsForeign() && i.ConvertedOn == nil
}

// Rate is how many dirhams the bank gave for one euro, once it did.
func (i Income) Rate() *float64 {
	if !i.IsForeign() || i.IsPending() || *i.ForeignAmount == 0 {
		return nil
	}

	rate := float64(i.Amount) / float64(*i.ForeignAmount)

	return &rate
}

// Name is who paid, and needs the client to be loaded.
func (i Income) Name() string {
	if i.Client != nil {
		return i.Client.Name
	}

	return text(i.ClientName)
}

// SearchEntries needs the client to be loaded.
func (i Income) SearchEntries() []search.Entry {
	return []search.Entry{{
		Label:    i.Name(),
		Detail:   i.ReceivedOn.Format("Jan 2, 2006"),
		Keywords: []string{"revenue", text(i.Note)},
		URL:      fmt.Sprintf("/income/%s/%d?quarter=%d", SelfEmployed, i.ReceivedOn.Year, QuarterOf(i.ReceivedOn)),
	}}
}
