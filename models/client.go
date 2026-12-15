package models

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/search"
)

type ClientType string

const (
	Individual ClientType = "individual"
	Company    ClientType = "company"
)

var ClientTypes = []ClientType{Individual, Company}

func (t ClientType) Label() string {
	if t == Company {
		return "Company"
	}

	return "Individual"
}

type ClientStatus string

const (
	ActiveClient ClientStatus = "active"
	// FlaggedClient is for someone to be careful with, like a client who doesn't pay.
	FlaggedClient  ClientStatus = "flagged"
	InactiveClient ClientStatus = "inactive"
	ArchivedClient ClientStatus = "archived"
)

var ClientStatuses = []ClientStatus{ActiveClient, FlaggedClient, InactiveClient, ArchivedClient}

func (s ClientStatus) Label() string {
	switch s {
	case FlaggedClient:
		return "Red flag"
	case InactiveClient:
		return "Inactive"
	case ArchivedClient:
		return "Archived"
	default:
		return "Active"
	}
}

// Client is who the user works for.
type Client struct {
	ID      int64        `json:"id"`
	UserID  int64        `json:"-"`
	Type    ClientType   `json:"type"`
	Status  ClientStatus `json:"status"`
	Name    string       `json:"name"`
	Country string       `json:"country"`
	// Identifiers has the ones that are filled in, by the key of their ClientIdentifier.
	Identifiers db.JSON[map[string]string] `json:"identifiers"`
	Email       *string                    `json:"email"`
	Phone       *string                    `json:"phone"`
	Address     *string                    `json:"address"`
	City        *string                    `json:"city"`
	// State is only for the United States.
	State     *string   `json:"state"`
	ZipCode   *string   `json:"zip_code"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    *User    `json:"-" model:"belongs_to"`
	Incomes []Income `json:"-" model:"has_many"`
}

// Currency is the one that the client pays in: euros for a client in France, and dirhams for all others.
func (c Client) Currency() string {
	if c.Country == "FR" {
		return EUR
	}

	return MAD
}

// Customer has what an invoice says about the client.
func (c Client) Customer() Customer {
	customer := Customer{
		Name:    c.Name,
		Address: c.postalAddress(),
		Country: c.Country,
		Email:   text(c.Email),
	}

	if c.Type == Company {
		customer.VATNumber = c.Identifiers.V[vat.Key]
		if number := c.Identifiers.V[sirenOrSiret.Key]; c.Country == "FR" && len(number) == 14 {
			customer.SIRET = number
		}
	}

	for _, identifier := range ClientIdentifiers(c.Type, c.Country) {
		if number, ok := c.Identifiers.V[identifier.Key]; ok && !identifier.isAccount() {
			customer.Identifier = identifier.onInvoice(number)

			if identifier.Key == sirenOrSiret.Key {
				// An invoice to a company in France has the SIREN, even when it was given the SIRET. A number from
				// before that isn't one is left out...
				if siren := SIREN(number); siren != "" {
					customer.Identifier = "SIREN " + siren
				} else {
					continue
				}
			}

			break
		}
	}

	return customer
}

func (c Client) postalAddress() string {
	city := text(c.ZipCode) + " " + text(c.City)
	if c.Country == "US" {
		city = strings.Trim(text(c.City)+", "+text(c.State), ", ") + " " + text(c.ZipCode)
	}

	return strings.TrimSpace(text(c.Address) + "\n" + strings.TrimSpace(city))
}

// SearchEntries has one for the client, who can also be found by everything else that is known about them.
func (c Client) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:    c.Name,
		Detail:   c.Type.Label() + ", " + country(&c.Country),
		Keywords: []string{text(c.Email), text(c.Phone), text(c.Address), text(c.City), text(c.State), text(c.ZipCode)},
		URL:      fmt.Sprintf("/clients/%d", c.ID),
	}

	if c.Status != ActiveClient {
		entry.Detail += ", " + c.Status.Label()
	}

	for _, identifier := range ClientIdentifiers(c.Type, c.Country) {
		if number, ok := c.Identifiers.V[identifier.Key]; ok {
			entry.Keywords = append(entry.Keywords, identifier.Label, number)
		}
	}

	return []search.Entry{entry}
}
