package models

import "time"

type Alert struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"-"`
	Category    string     `json:"category"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	URL         string     `json:"-"`
	ReadAt      *time.Time `json:"read_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"-"`

	User *User `json:"-" model:"belongs_to"`
}
