package models

import (
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/search"
)

// ExpenseSheet has what an organization spends and earns in a year. Every year has lines of its own.
type ExpenseSheet struct {
	ID             int64                  `json:"id"`
	OrganizationID int64                  `json:"-"`
	Year           int                    `json:"year"`
	Lines          db.JSON[[]ExpenseLine] `json:"lines"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`

	Organization *Organization `json:"-" model:"belongs_to"`
}

// SearchEntries needs the organization to be loaded.
func (s ExpenseSheet) SearchEntries() []search.Entry {
	entries := make([]search.Entry, len(s.Lines.V))
	for i, line := range s.Lines.V {
		entries[i] = search.Entry{
			Label:    line.Name,
			Detail:   s.Organization.Type.Label() + ", " + strconv.Itoa(s.Year),
			Keywords: []string{string(line.Type)},
			URL:      fmt.Sprintf("/expenses/%s/%d", s.Organization.Type, s.Year),
		}
	}

	return entries
}

type ExpenseLineType string

const (
	FixedExpense    ExpenseLineType = "fixed"
	VariableExpense ExpenseLineType = "variable"
	Income          ExpenseLineType = "income"
)

var ExpenseLineTypes = []ExpenseLineType{FixedExpense, VariableExpense, Income}

type ExpenseLine struct {
	ID   string          `json:"id"`
	Type ExpenseLineType `json:"type"`
	Name string          `json:"name"`
	// Amounts are in cents, from January to December.
	Amounts []int64 `json:"amounts"`
	// Repeats is what last filled in the months by itself, if anything did.
	Repeats *ExpenseRepetition `json:"repeats"`
}

// maxAmount is still exact in JavaScript.
const maxAmount = 1_000_000_000_000_000

func (l *ExpenseLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ID, rule.Required, rule.Max(50)),
		rule.Field(&l.Type, rule.Required, rule.In(ExpenseLineTypes...)),
		rule.Field(&l.Name, rule.Required, rule.Max(100)),
		rule.Field(&l.Amounts, rule.Required, rule.Size(12), rule.Each(rule.Between(-maxAmount, maxAmount))),
	)
}

type ExpenseRepetition struct {
	// Amount is in cents.
	Amount int64 `json:"amount"`
	// Every is the number of months from one time to the next.
	Every int `json:"every"`
	// From is the first month, where January is 0.
	From int `json:"from"`
}

func (r *ExpenseRepetition) Rules() validation.Rules {
	return validation.For(r,
		rule.Field(&r.Amount, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&r.Every, rule.Between(1, 12)),
		rule.Field(&r.From, rule.Between(0, 11)),
	)
}
