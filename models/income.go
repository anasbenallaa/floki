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
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
	Client       *Client       `json:"-" model:"belongs_to"`
	Invoice      *Invoice      `json:"-" model:"has_one"`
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
