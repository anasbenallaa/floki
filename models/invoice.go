package models

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/search"
)

// Invoice is for income, which has its client, date and amount. It's added together with it.
type Invoice struct {
	ID             int64 `json:"id"`
	OrganizationID int64 `json:"-"`
	IncomeID       int64 `json:"-"`
	// InvoiceDesignID is only for another design than the default one.
	InvoiceDesignID *int64 `json:"invoice_design_id"`
	Number          string `json:"number"`
	// SavedCustomer is only for a client who was deleted since.
	SavedCustomer *db.JSON[Customer] `json:"-"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`

	Organization  *Organization  `json:"-" model:"belongs_to"`
	Income        *Income        `json:"-" model:"belongs_to"`
	InvoiceDesign *InvoiceDesign `json:"-" model:"belongs_to"`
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
}

// Customer needs the income to be loaded with its client.
func (i Invoice) Customer() Customer {
	name := i.Income.Name()

	if i.Income.Client != nil {
		return i.Income.Client.Customer()
	}
	if i.SavedCustomer != nil && i.SavedCustomer.V.Name == name {
		return i.SavedCustomer.V
	}

	return Customer{Name: name}
}

// SearchEntries needs the income to be loaded with its client.
func (i Invoice) SearchEntries() []search.Entry {
	return []search.Entry{{
		Label:    i.Number,
		Detail:   i.Income.Name() + ", " + i.Income.ReceivedOn.Format("Jan 2, 2006"),
		Keywords: []string{text(i.Income.Note)},
		URL:      fmt.Sprintf("/invoices/%d", i.ID),
	}}
}

// NextInvoiceNumber counts on from the last invoice of the year, so it follows the ones that the user writes. It needs
// all invoices of the organization in the order they were added, with their income.
func NextInvoiceNumber(invoices []Invoice, year int) string {
	taken := map[string]bool{}
	last := fmt.Sprintf("%d000", year)

	for _, invoice := range invoices {
		taken[invoice.Number] = true

		if invoice.Income.ReceivedOn.Year == year && lastDigits.MatchString(invoice.Number) {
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
