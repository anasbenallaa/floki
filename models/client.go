package models

import (
	"fmt"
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

// Client is who the user works for.
type Client struct {
	ID      int64      `json:"id"`
	UserID  int64      `json:"-"`
	Type    ClientType `json:"type"`
	Name    string     `json:"name"`
	Country string     `json:"country"`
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

// SearchEntries has one for the client, who can also be found by everything else that is known about them.
func (c Client) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:    c.Name,
		Detail:   c.Type.Label() + ", " + country(&c.Country),
		Keywords: []string{text(c.Email), text(c.Phone), text(c.Address), text(c.City), text(c.State), text(c.ZipCode)},
		URL:      fmt.Sprintf("/clients/%d", c.ID),
	}

	for _, identifier := range ClientIdentifiers(c.Type, c.Country) {
		if number, ok := c.Identifiers.V[identifier.Key]; ok {
			entry.Keywords = append(entry.Keywords, identifier.Label, number)
		}
	}

	return []search.Entry{entry}
}
