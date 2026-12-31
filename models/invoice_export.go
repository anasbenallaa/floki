package models

import "time"

const (
	InvoiceExportPending    = "pending"
	InvoiceExportProcessing = "processing"
	InvoiceExportReady      = "ready"
	InvoiceExportFailed     = "failed"
)

// InvoiceExport is one PDF of the self-employed invoices of a year, or of one quarter, that is made in the background.
type InvoiceExport struct {
	ID             int64
	OrganizationID int64
	UserID         int64
	Year           int64
	// Quarter is 0 for the whole year.
	Quarter     int64
	Status      string
	Fingerprint *string
	Path        *string
	Filename    string
	// TokenHash is only set while the headless browser draws the PDF.
	TokenHash *string
	Attempts  int64
	StartedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time

	Organization *Organization `model:"belongs_to"`
}
