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
	OtherDocument          DocumentType = "other"
)

var DocumentTypes = []DocumentType{ArticlesOfOrganization, EINLetter, Form5472, AnnualReport, OtherDocument}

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
	default:
		return "Other"
	}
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

func (d Document) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:  d.Title,
		Detail: d.Type.Label(),
		URL:    fmt.Sprintf("/settings/llc/documents/%d", d.ID),
		IsFile: true,
	}
	if d.Year != nil {
		entry.Keywords = []string{strconv.Itoa(*d.Year)}
	}

	return []search.Entry{entry}
}
