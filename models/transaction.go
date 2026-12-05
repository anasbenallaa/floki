package models

import (
	"fmt"
	"math"
	"slices"
	"time"

	"go.laravel.com/date"

	"app/search"
)

type TransactionType string

const (
	MoneyIn  TransactionType = "in"
	MoneyOut TransactionType = "out"
	Transfer TransactionType = "transfer"
)

var TransactionTypes = []TransactionType{MoneyIn, MoneyOut, Transfer}

// TransactionCurrencies are those of the accounts, and the dirham, which the owner may pay in personally.
var TransactionCurrencies = append(slices.Clone(AccountCurrencies), "MAD")

// Transaction is money of the LLC that came into one of its accounts, went out of one, or moved from one to another.
// Its amounts are in cents of its currency, which is the one of its account.
type Transaction struct {
	ID             int64           `json:"id"`
	OrganizationID int64           `json:"-"`
	Type           TransactionType `json:"type"`
	Date           date.Date       `json:"date"`
	// AccountID is nil for an expense that the owner paid personally.
	AccountID   *int64 `json:"account_id"`
	ToAccountID *int64 `json:"to_account_id"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	// Fee is what the account was charged as well, or what was kept of money that came in.
	Fee int64 `json:"fee"`
	// ToAmount is what reached the other account of a transfer, in its currency.
	ToAmount *int64 `json:"to_amount"`
	// USDRate is what one unit of the currency was worth in dollars on the day, and MADRate what a dollar was worth in
	// dirhams.
	USDRate  float64   `json:"usd_rate"`
	MADRate  float64   `json:"mad_rate"`
	Category *Category `json:"category"`
	ClientID *int64    `json:"client_id"`
	// Counterparty is who paid or got paid, unless it's a saved client.
	Counterparty *string `json:"counterparty"`
	Description  *string `json:"description"`
	Note         *string `json:"note"`
	// IsDraft is for a transaction with details still missing, which is in the balances but not yet in the numbers.
	IsDraft   bool      `json:"is_draft"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
	Client       *Client       `json:"-" model:"belongs_to"`
}

// IsPaidByOwner is for an expense that the owner paid personally, which is money that they put into the company.
func (t Transaction) IsPaidByOwner() bool {
	return t.Type == MoneyOut && t.AccountID == nil
}

func (t Transaction) AmountUSD() int64 {
	return inDollars(t.Amount, t.USDRate)
}

func (t Transaction) FeeUSD() int64 {
	return inDollars(t.Fee, t.USDRate)
}

// Revenue is what it brought in, in cents of a dollar. Drafts aren't counted until they're done.
func (t Transaction) Revenue() int64 {
	if t.IsDraft || t.kind() != IncomeCategory {
		return 0
	}

	return t.AmountUSD()
}

// Expenses is what it cost with its fee, in cents of a dollar. Money that came back for an expense makes them smaller.
func (t Transaction) Expenses() int64 {
	if t.IsDraft {
		return 0
	}

	expenses := t.FeeUSD()
	if t.kind() == ExpenseCategory {
		expenses += t.signedUSD()
	}

	return expenses
}

func (t Transaction) Profit() int64 {
	return t.Revenue() - t.Expenses()
}

// ProfitMAD is the profit in cents of a dirham, at the rate of its day.
func (t Transaction) ProfitMAD() int64 {
	return int64(math.Round(float64(t.Profit()) * t.MADRate))
}

// OwnerMoney is what went between the company and its owner, in cents of a dollar, which Form 5472 reports.
func (t Transaction) OwnerMoney() (Category, int64) {
	switch {
	case t.IsDraft:
		return "", 0
	case t.IsPaidByOwner():
		return OwnerContribution, t.AmountUSD() + t.FeeUSD()
	case t.kind() == OwnerCategory:
		return *t.Category, t.AmountUSD()
	default:
		return "", 0
	}
}

// ChangeTo is what it added to the balance of an account, in the account's currency. It takes away when it's negative.
func (t Transaction) ChangeTo(accountID int64) (change int64) {
	if t.AccountID != nil && *t.AccountID == accountID {
		if t.Type == MoneyIn {
			change += t.Amount - t.Fee
		} else {
			change -= t.Amount + t.Fee
		}
	}

	if t.ToAccountID != nil && *t.ToAccountID == accountID && t.ToAmount != nil {
		change += *t.ToAmount
	}

	return change
}

// SearchEntries needs the client to be loaded.
func (t Transaction) SearchEntries() []search.Entry {
	label := text(t.Description)
	if label == "" {
		label = t.Name()
	}
	if label == "" && t.Category != nil {
		label = t.Category.Label()
	}

	entry := search.Entry{
		Label:    label,
		Detail:   t.Date.Format("Jan 2, 2006"),
		Keywords: []string{t.Name(), text(t.Note)},
		URL:      fmt.Sprintf("/income/%s/%d?quarter=%d", LLC, t.Date.Year, QuarterOf(t.Date)),
	}
	if t.Category != nil {
		entry.Keywords = append(entry.Keywords, t.Category.Label())
	}

	return []search.Entry{entry}
}

// Name is who paid or got paid, and needs the client to be loaded.
func (t Transaction) Name() string {
	if t.Client != nil {
		return t.Client.Name
	}

	return text(t.Counterparty)
}

func (t Transaction) kind() CategoryKind {
	if t.Category == nil {
		return ""
	}

	return t.Category.Details().Kind
}

// signedUSD is the amount in cents of a dollar, below zero for money that came in.
func (t Transaction) signedUSD() int64 {
	if t.Type == MoneyIn {
		return -t.AmountUSD()
	}

	return t.AmountUSD()
}

func inDollars(amount int64, rate float64) int64 {
	return int64(math.Round(float64(amount) * rate))
}
