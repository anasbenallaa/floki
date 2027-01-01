package models

import (
	"time"

	"go.laravel.com/date"
)

// PersonalExpense is a single daily personal spending entry in Moroccan dirhams (cents).
// It belongs directly to the user and never enters self-employed or LLC business totals.
type PersonalExpense struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Date      date.Date `json:"date"`
	Label     string    `json:"label"`
	Amount    int64     `json:"amount"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}
