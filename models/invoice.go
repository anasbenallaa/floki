package models

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/search"
)

// Invoice starts as a proforma, which becomes an invoice once the client pays it. Then it has its income, which has
// its client, day and total.
type Invoice struct {
	ID             int64 `json:"id"`
	OrganizationID int64 `json:"-"`
	// IncomeID is only for invoices that were paid.
	IncomeID *int64 `json:"-"`
	ClientID *int64 `json:"client_id"`
	// ClientName is only for someone who isn't saved as a client.
	ClientName *string `json:"client_name"`
	// InvoiceDesignID is only for another design than the default one.
	InvoiceDesignID *int64                 `json:"invoice_design_id"`
	Number          string                 `json:"number"`
	IssuedOn        date.Date              `json:"issued_on"`
	Lines           db.JSON[[]InvoiceLine] `json:"lines"`
	// Currency is only for an invoice in euros, as the ones without are in dirhams.
	Currency *string `json:"currency"`
	// Note is only for an invoice that the user wrote one on, and is printed on it.
	Note *string `json:"note"`
	// SavedCustomer is only for a client who was deleted since.
	SavedCustomer *db.JSON[Customer] `json:"-"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`

	Organization  *Organization  `json:"-" model:"belongs_to"`
	Income        *Income        `json:"-" model:"belongs_to"`
	Client        *Client        `json:"-" model:"belongs_to"`
	InvoiceDesign *InvoiceDesign `json:"-" model:"belongs_to"`
}

const (
	MAD = "MAD"
	EUR = "EUR"
)

// CurrencyCode is MAD unless the invoice is in euros.
func (i Invoice) CurrencyCode() string {
	if i.Currency == nil {
		return MAD
	}

	return *i.Currency
}

// InvoiceLine is a service on an invoice.
type InvoiceLine struct {
	Description string `json:"description"`
	// Quantity may have decimals, like for half a day.
	Quantity float64 `json:"quantity"`
	// Price is in cents, for one.
	Price int64 `json:"price"`
}

// MaxPrice keeps a full invoice below MaxAmount.
const MaxPrice = 100_000_000_000

func (l *InvoiceLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.Description, rule.Required, rule.Max(255)),
		rule.Field(&l.Quantity, rule.Required, rule.Between(0.01, 100_000.0), rule.DecimalBetween(0, 2)),
		rule.Field(&l.Price, rule.Required, rule.Message(rule.Between(1, MaxPrice), "Write a price above zero.")),
	)
}

// Amount is in cents, which are rounded when the quantity has decimals.
func (l InvoiceLine) Amount() int64 {
	return int64(math.Round(l.Quantity * float64(l.Price)))
}

// TotalOf is in cents.
func TotalOf(lines []InvoiceLine) (total int64) {
	for _, line := range lines {
		total += line.Amount()
	}

	return total
}

func (i Invoice) IsProforma() bool {
	return i.IncomeID == nil
}

func (i Invoice) Total() int64 {
	return TotalOf(i.Lines.V)
}

// Summary says what the invoice is for, short enough for its income.
func (i Invoice) Summary() string {
	descriptions := make([]string, len(i.Lines.V))
	for n, line := range i.Lines.V {
		descriptions[n] = line.Description
	}

	summary := []rune(strings.Join(descriptions, ", "))
	if len(summary) > 255 {
		return string(summary[:254]) + "…"
	}

	return string(summary)
}

// Customer is who an invoice is for.
type Customer struct {
	Name string `json:"name"`
	// Identifier is the number of a company or an identity card.
	Identifier string `json:"identifier"`
	// Address is without the country, as each design writes it in its own language.
	Address string `json:"address"`
	Country string `json:"country"`
	Email   string `json:"email"`
	// VATNumber is the intra-EU one of a client in Europe, and SIRET is the 14 digits that a company in France may
	// have given, which start with its SIREN.
	VATNumber string `json:"vat_number"`
	SIRET     string `json:"siret"`
}

// Name is who the invoice is for, and needs the client to be loaded.
func (i Invoice) Name() string {
	if i.Client != nil {
		return i.Client.Name
	}

	return text(i.ClientName)
}

// Customer needs the client to be loaded.
func (i Invoice) Customer() Customer {
	if i.Client != nil {
		return i.Client.Customer()
	}
	if i.SavedCustomer != nil && i.SavedCustomer.V.Name == i.Name() {
		return i.SavedCustomer.V
	}

	return Customer{Name: i.Name()}
}

// SearchEntries needs the client to be loaded.
func (i Invoice) SearchEntries() []search.Entry {
	keywords := []string{i.Summary()}
	if i.IsProforma() {
		keywords = append(keywords, "proforma")
	}

	return []search.Entry{{
		Label:    i.Number,
		Detail:   i.Name() + ", " + i.IssuedOn.Format("Jan 2, 2006"),
		Keywords: keywords,
		URL:      fmt.Sprintf("/invoices/%d", i.ID),
	}}
}

// NextInvoiceNumber counts on from the last number of the year that invoices of the same kind have, so it follows the
// ones that the user writes. Proformas have numbers of their own, so a proforma that isn't paid leaves no gap between
// invoices. It needs all invoices of the organization in the order they were added.
func NextInvoiceNumber(invoices []Invoice, proforma bool, year int) string {
	taken := map[string]bool{}
	last := fmt.Sprintf("%d000", year)
	if proforma {
		last = "PF" + last
	}

	for _, invoice := range invoices {
		taken[invoice.Number] = true

		if invoice.IsProforma() == proforma && invoice.IssuedOn.Year == year && lastDigits.MatchString(invoice.Number) {
			last = invoice.Number
		}
	}

	next := numberAfter(last)
	for taken[next] {
		next = numberAfter(next)
	}

	return next
}

// lastDigits are few enough to count with.
var lastDigits = regexp.MustCompile(`\d{1,9}$`)

func numberAfter(number string) string {
	digits := lastDigits.FindString(number)
	count, _ := strconv.Atoi(digits)

	return fmt.Sprintf("%s%0*d", strings.TrimSuffix(number, digits), len(digits), count+1)
}
