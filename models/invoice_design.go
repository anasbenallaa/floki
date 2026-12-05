package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/search"
)

// InvoiceDesign is a way to lay out the invoices of an organization, which uses the default one unless told otherwise.
type InvoiceDesign struct {
	ID             int64                  `json:"id"`
	OrganizationID int64                  `json:"-"`
	Name           string                 `json:"name"`
	IsDefault      bool                   `json:"is_default"`
	Layout         db.JSON[InvoiceLayout] `json:"layout"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
}

func (d InvoiceDesign) SearchEntries() []search.Entry {
	entry := search.Entry{Label: d.Name, URL: fmt.Sprintf("/settings/invoices/%d", d.ID)}
	if d.Organization != nil {
		entry.Detail = d.Organization.Type.Label()
	}

	return []search.Entry{entry}
}

// InvoiceLayout has the blocks of each part of the paper. Which settings there are is up to the editor,
// which also knows the defaults of the ones that are missing.
type InvoiceLayout struct {
	Settings InvoiceSettings `json:"settings"`
	Header   []InvoiceBlock  `json:"header"`
	Body     []InvoiceBlock  `json:"body"`
	Footer   []InvoiceBlock  `json:"footer"`
}

type InvoiceSettings map[string]any

type InvoiceBlock struct {
	ID       string           `json:"id"`
	Type     InvoiceBlockType `json:"type"`
	Hidden   bool             `json:"hidden"`
	Settings InvoiceSettings  `json:"settings"`
}

type InvoiceBlockType string

var InvoiceBlockTypes = []InvoiceBlockType{"text", "logo", "items", "totals", "signature", "stamp", "divider", "spacer"}

func (l *InvoiceLayout) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.Settings, settingRules()...),
		rule.Field(&l.Header, rule.Max(100)),
		rule.Field(&l.Body, rule.Max(100)),
		rule.Field(&l.Footer, rule.Max(100)),
	)
}

func (b *InvoiceBlock) Rules() validation.Rules {
	return validation.For(b,
		rule.Field(&b.ID, rule.Required, rule.Max(50)),
		rule.Field(&b.Type, rule.Required, rule.In(InvoiceBlockTypes...)),
		rule.Field(&b.Settings, settingRules()...),
	)
}

func settingRules() []validation.Rule {
	return []validation.Rule{rule.Max(50), rule.Each(rule.Func(validateSetting))}
}

func validateSetting(_ context.Context, field validation.Field) error {
	switch value := field.Value.(type) {
	case nil, bool, float64:
		return nil
	case string:
		if len(value) <= 5000 {
			return nil
		}
	}

	return field.Fail("This setting can't be saved.")
}
