package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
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
