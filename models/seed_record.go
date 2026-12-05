package models

import "time"

// SeedRecord remembers which record a seeder made from a row of its source, so that seeding again doesn't add it twice.
type SeedRecord struct {
	ID             int64  `json:"id"`
	OrganizationID int64  `json:"-"`
	Kind           string `json:"kind"`
	SourceID       int64  `json:"source_id"`
	// RecordID is the ID of the record that the row became, in the table that its kind says.
	RecordID  int64     `json:"record_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
}
