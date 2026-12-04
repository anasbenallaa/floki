package models

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"

	"app/search"
)

// Login is how the user logs in to one or more websites.
type Login struct {
	ID        int64                    `json:"id"`
	UserID    int64                    `json:"-"`
	Websites  db.JSON[[]string]        `json:"websites"`
	Username  *string                  `json:"username"`
	Password  crypt.Encrypted[string]  `json:"-"`
	Notes     *crypt.Encrypted[string] `json:"-"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

// SearchEntries has only what the vault lists while it's locked.
func (l Login) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label: strings.Join(l.Websites.V, ", "),
		URL:   fmt.Sprintf("/vault/logins/%d", l.ID),
	}
	if l.Username != nil {
		entry.Detail = *l.Username
	}

	return []search.Entry{entry}
}
