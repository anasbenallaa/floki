package models

import (
	"fmt"
	"strconv"
	"time"

	"app/search"
)

type DocumentType string

const (
	ArticlesOfOrganization DocumentType = "articles"
	EINLetter              DocumentType = "ein_letter"
	Form5472               DocumentType = "form_5472"
	AnnualReport           DocumentType = "annual_report"
	AEAttestation          DocumentType = "ae_attestation"
	CNSSAttestation        DocumentType = "cnss_attestation"
	OtherDocument          DocumentType = "other"
)

// DocumentTypes are the papers of an LLC.
var DocumentTypes = []DocumentType{ArticlesOfOrganization, EINLetter, Form5472, AnnualReport, OtherDocument}

// SelfEmployedDocumentTypes are the papers of a self-employed activity.
var SelfEmployedDocumentTypes = []DocumentType{AEAttestation, CNSSAttestation, OtherDocument}

func DocumentTypesOf(kind OrganizationType) []DocumentType {
	if kind == SelfEmployed {
		return SelfEmployedDocumentTypes
	}

	return DocumentTypes
}

func (t DocumentType) Label() string {
	switch t {
	case ArticlesOfOrganization:
		return "Articles of Organization"
	case EINLetter:
		return "EIN letter (CP 575)"
	case Form5472:
		return "Filed Form 5472 / 1120"
	case AnnualReport:
		return "Wyoming Annual Report"
	case AEAttestation:
		return "Attestation auto-entrepreneur (AE)"
	case CNSSAttestation:
		return "Attestation CNSS"
	default:
		return "Other"
	}
}

// DocumentTypeOption is a type that a page can offer when adding a document.
type DocumentTypeOption struct {
	Value DocumentType `json:"value"`
	Label string       `json:"label"`
}

func DocumentTypeOptions(kind OrganizationType) []DocumentTypeOption {
	types := DocumentTypesOf(kind)
	options := make([]DocumentTypeOption, len(types))
	for i, value := range types {
		options[i] = DocumentTypeOption{Value: value, Label: value.Label()}
	}

	return options
}

type Document struct {
	ID             int64        `json:"id"`
	OrganizationID int64        `json:"-"`
	Type           DocumentType `json:"type"`
	Title          string       `json:"title"`
	Year           *int         `json:"year"`
	Path           string       `json:"-"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"-"`

	Organization *Organization `json:"-" model:"belongs_to"`
}

// Page is where the file can be opened, on the settings of its organization.
func (d Document) Page() string {
	kind := LLC
	if d.Organization != nil {
		kind = d.Organization.Type
	}

	return fmt.Sprintf("/settings/%s/documents/%d", kind, d.ID)
}

func (d Document) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:  d.Title,
		Detail: d.Type.Label(),
		URL:    d.Page(),
		IsFile: true,
	}
	if d.Year != nil {
		entry.Keywords = []string{strconv.Itoa(*d.Year)}
	}

	return []search.Entry{entry}
}
