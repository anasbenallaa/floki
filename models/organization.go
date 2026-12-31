package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"app/search"
)

type OrganizationType string

const (
	SelfEmployed OrganizationType = "self-employed"
	LLC          OrganizationType = "llc"
)

var OrganizationTypes = []OrganizationType{SelfEmployed, LLC}

func (t OrganizationType) Label() string {
	if t == LLC {
		return "LLC"
	}

	return "Self-employed"
}

type Organization struct {
	ID            int64            `json:"id"`
	UserID        int64            `json:"-"`
	Type          OrganizationType `json:"type"`
	Name          *string          `json:"name"`
	Address       *string          `json:"address"`
	City          *string          `json:"city"`
	ZipCode       *string          `json:"zip_code"`
	LogoPath      *string          `json:"logo_path"`
	SignaturePath *string          `json:"signature_path"`
	StampPath     *string          `json:"stamp_path"`

	// Self-employed in Morocco. FiscalID is the "identifiant fiscal", or IF.
	Profession *string `json:"profession"`
	ICE        *string `json:"ice"`
	FiscalID   *string `json:"fiscal_id"`
	CNSS       *string `json:"cnss"`
	Patente    *string `json:"patente"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`

	// LLC in the United States.
	EIN      *string    `json:"ein"`
	FormedOn *date.Date `json:"formed_on"`
	// WyomingFilingID is the ID of the company at the Secretary of State of Wyoming, like 2026-002082558.
	WyomingFilingID *string    `json:"wyoming_filing_id"`
	State           *string    `json:"state"`
	FiscalYearEnd   *string    `json:"fiscal_year_end"`
	AgentName       *string    `json:"agent_name"`
	AgentRenewsOn   *date.Date `json:"agent_renews_on"`
	AgentAddress    *string    `json:"agent_address"`
	OwnerName       *string    `json:"owner_name"`
	OwnerCountry    *string    `json:"owner_country"`
	OwnerTaxID      *string    `json:"owner_tax_id"`
	OwnerTIN        *string    `json:"owner_tin"`
	OwnerAddress    *string    `json:"owner_address"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User           *User           `json:"-" model:"belongs_to"`
	Documents      []Document      `json:"-" model:"has_many"`
	Accounts       []Account       `json:"-" model:"has_many"`
	InvoiceDesigns []InvoiceDesign `json:"-" model:"has_many"`
	ExpenseSheets  []ExpenseSheet  `json:"-" model:"has_many"`
	Loans          []Loan          `json:"-" model:"has_many"`
	Incomes        []Income        `json:"-" model:"has_many"`
	Invoices       []Invoice       `json:"-" model:"has_many"`
	Declarations   []Declaration   `json:"-" model:"has_many"`
	Transactions   []Transaction   `json:"-" model:"has_many"`
	LockedMonths   []LockedMonth   `json:"-" model:"has_many"`
	Filings        []Filing        `json:"-" model:"has_many"`
	WiseSyncs      []WiseSync      `json:"-" model:"has_many"`
	WiseImports    []WiseImport    `json:"-" model:"has_many"`
	StripeSyncs    []StripeSync    `json:"-" model:"has_many"`
	StripeImports  []StripeImport  `json:"-" model:"has_many"`
}

// Directory holds all of the organization's files, so they can be found and deleted together.
func (o Organization) Directory() string {
	return fmt.Sprintf("organizations/%d", o.ID)
}

// InvoiceDirectory holds the images that were added to the organization's invoice designs.
func (o Organization) InvoiceDirectory() string {
	return o.Directory() + "/invoices"
}

// OrganizationDetail is something that the organization's page asks for.
type OrganizationDetail struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Value is empty when it isn't filled in.
	Value string `json:"value"`
}

// Details has the details of the organization's type, in the order and with the labels of its page.
func (o Organization) Details() []OrganizationDetail {
	if o.Type == LLC {
		return []OrganizationDetail{
			{"name", "Legal name", text(o.Name)},
			{"ein", "EIN", text(o.EIN)},
			{"formed_on", "Formed on", day(o.FormedOn)},
			{"fiscal_year_end", "Fiscal year end", text(o.FiscalYearEnd)},
			{"address", "Mailing address", text(o.Address)},
			{"city", "City", text(o.City)},
			{"state", "State", text(o.State)},
			{"zip_code", "ZIP code", text(o.ZipCode)},
			{"agent_name", "Registered agent name", text(o.AgentName)},
			{"agent_renews_on", "Registered agent renewal date", day(o.AgentRenewsOn)},
			{"agent_address", "Registered agent address", text(o.AgentAddress)},
			{"owner_name", "Owner name", text(o.OwnerName)},
			{"owner_country", "Owner country", country(o.OwnerCountry)},
			{"owner_tax_id", "Owner foreign tax ID", text(o.OwnerTaxID)},
			{"owner_tin", "Owner US TIN", text(o.OwnerTIN)},
			{"owner_address", "Owner address", text(o.OwnerAddress)},
		}
	}

	return []OrganizationDetail{
		{"name", "Name", text(o.Name)},
		{"profession", "Profession", text(o.Profession)},
		{"ice", "ICE", text(o.ICE)},
		{"fiscal_id", "IF", text(o.FiscalID)},
		{"cnss", "CNSS", text(o.CNSS)},
		{"patente", "Patente", text(o.Patente)},
		{"phone", "Phone", text(o.Phone)},
		{"email", "Email", text(o.Email)},
		{"address", "Address", text(o.Address)},
		{"city", "City", text(o.City)},
		{"zip_code", "ZIP code", text(o.ZipCode)},
	}
}

// SearchEntries has the details that are filled in.
func (o Organization) SearchEntries() []search.Entry {
	var entries []search.Entry
	for _, detail := range o.Details() {
		if detail.Value != "" {
			entries = append(entries, search.Entry{Label: detail.Label, Detail: detail.Value, URL: "/settings/" + string(o.Type)})
		}
	}

	return entries
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func day(value *date.Date) string {
	if value == nil {
		return ""
	}

	return value.Format("January 2, 2006")
}

func country(code *string) string {
	region, err := language.ParseRegion(text(code))
	if err != nil {
		return text(code)
	}

	return display.English.Regions().Name(region)
}
