package models

import (
	"time"

	"go.laravel.com/date"
)

// LockedMonth is a month of the LLC's books that is done, so its transactions stay as they are.
type LockedMonth struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"-"`
	Year           int       `json:"year"`
	Month          int       `json:"month"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
}

func (m LockedMonth) Has(day date.Date) bool {
	return m.Year == day.Year && m.Month == int(day.Month)
}
