package models

import (
	"time"

	"go.laravel.com/date"

	"app/search"
)

type AccountType string

const (
	BankAccount      AccountType = "bank"
	PaymentProcessor AccountType = "processor"
)

var AccountTypes = []AccountType{BankAccount, PaymentProcessor}

func (t AccountType) Label() string {
	if t == PaymentProcessor {
		return "Payment processor"
	}

	return "Bank"
}

type AccountProvider string

const (
	Wise     AccountProvider = "wise"
	Payoneer AccountProvider = "payoneer"
	PayPal   AccountProvider = "paypal"
	Stripe   AccountProvider = "stripe"
)

var AccountProviders = []AccountProvider{Wise, Payoneer, PayPal, Stripe}

// AccountCurrencies are the ones that the European Central Bank has rates for, among those that accounts often have.
var AccountCurrencies = []string{"USD", "EUR", "GBP", "CAD", "AUD", "CHF"}

// Account is where an organization keeps its money, in one currency. A bank with more of them has an account for each.
type Account struct {
	ID             int64            `json:"id"`
	OrganizationID int64            `json:"-"`
	Name           string           `json:"name"`
	Type           AccountType      `json:"type"`
	Provider       *AccountProvider `json:"provider"`
	Currency       string           `json:"currency"`
	// OpeningBalance and StatementBalance are in cents.
	OpeningBalance   int64      `json:"opening_balance"`
	OpenedOn         *date.Date `json:"opened_on"`
	StatementBalance *int64     `json:"statement_balance"`
	StatementOn      *date.Date `json:"statement_on"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
}

// BalanceOn is what the account held at the end of a day, or after all of the transactions without one. Those before
// its opening date are in its opening balance already. Drafts count, as the money moved all the same.
func (a Account) BalanceOn(transactions []Transaction, day *date.Date) int64 {
	balance := a.OpeningBalance
	for _, transaction := range transactions {
		if a.OpenedOn != nil && transaction.Date.Before(*a.OpenedOn) || day != nil && transaction.Date.After(*day) {
			continue
		}

		balance += transaction.ChangeTo(a.ID)
	}

	return balance
}

func (a Account) SearchEntries() []search.Entry {
	entry := search.Entry{
		Label:  a.Name,
		Detail: a.Type.Label() + ", " + a.Currency,
		URL:    "/settings/llc",
	}
	if a.Provider != nil {
		entry.Keywords = []string{string(*a.Provider)}
	}

	return []search.Entry{entry}
}
