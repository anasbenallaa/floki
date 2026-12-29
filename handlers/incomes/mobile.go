package incomes

import (
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type mobileFilters struct {
	Month int `json:"month"`
}

type mobileMonth struct {
	Month int `json:"month"`
	totals
	Locked bool `json:"locked"`
}

type mobileEntry struct {
	ID               int64     `json:"id"`
	Date             date.Date `json:"date"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	Category         string    `json:"category"`
	Account          string    `json:"account"`
	Direction        string    `json:"direction"`
	Status           string    `json:"status"`
	Amount           int64     `json:"amount"`
	OriginalAmount   int64     `json:"original_amount"`
	OriginalCurrency string    `json:"original_currency"`
	Fee              int64     `json:"fee"`
	InvoiceID        *int64    `json:"invoice_id"`
}

type mobileQuarter struct {
	Number   int       `json:"number"`
	Revenue  int64     `json:"revenue"`
	Due      int64     `json:"due"`
	Profit   int64     `json:"profit"`
	DueOn    date.Date `json:"due_on"`
	Declared bool      `json:"declared"`
}

type mobileAccount struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

type mobileLedger struct {
	Organization models.OrganizationType `json:"organization"`
	Year         int                     `json:"year"`
	FirstYear    int                     `json:"first_year"`
	LastYear     int                     `json:"last_year"`
	Currency     string                  `json:"currency"`
	Totals       totals                  `json:"totals"`
	Months       []mobileMonth           `json:"months"`
	Entries      []mobileEntry           `json:"entries"`
	Waiting      []mobileEntry           `json:"waiting"`
	Quarters     []mobileQuarter         `json:"quarters"`
	Accounts     []mobileAccount         `json:"accounts"`
}

func MobileShow(r *web.Request) *web.Response {
	kind := models.OrganizationType(r.PathValue("organization"))
	lastYear := actions.LatestDay(r).Year

	year, err := r.PathInt("year")
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(models.OrganizationTypes, kind) || year < models.FirstYear || year > int64(lastYear) {
		return web.Abort(http.StatusNotFound)
	}
	var filters mobileFilters
	if given := r.URL.Query().Get("month"); given != "" {
		if filters.Month, err = strconv.Atoi(given); err != nil || filters.Month < 1 || filters.Month > 12 {
			return web.Abortf(http.StatusBadRequest, "The month is from 1 to 12.")
		}
	}

	out := mobileLedger{
		Organization: kind, Year: int(year), FirstYear: models.FirstYear, LastYear: lastYear,
		Months: make([]mobileMonth, 12), Entries: []mobileEntry{}, Waiting: []mobileEntry{},
		Quarters: []mobileQuarter{}, Accounts: []mobileAccount{},
	}
	for i := range out.Months {
		out.Months[i].Month = i + 1
	}

	if kind == models.LLC {
		err = out.fillLedger(r)
	} else {
		err = out.fillBooks(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	for _, m := range out.Months {
		out.Totals.Revenue += m.Revenue
		out.Totals.Expenses += m.Expenses
		out.Totals.Profit += m.Profit
		out.Totals.Withdrawals += m.Withdrawals
	}
	if filters.Month > 0 {
		out.Entries = slices.DeleteFunc(out.Entries, func(e mobileEntry) bool { return int(e.Date.Month) != filters.Month })
	}

	return web.JSON(out)
}

func (out *mobileLedger) fillLedger(r *web.Request) error {
	l, err := readLedger(r, out.Year)
	if err != nil {
		return err
	}
	out.Currency = "USD"
	for i, m := range l.Months {
		out.Months[i].totals = m
		out.Months[i].Locked = slices.Contains(l.LockedMonths, i+1)
	}

	names := map[int64]string{}
	for _, a := range l.Accounts {
		names[a.ID] = a.Name
		if a.IsActive {
			out.Accounts = append(out.Accounts, mobileAccount{a.ID, a.Name, a.Currency, a.Balance})
		}
	}

	for _, e := range l.Entries {
		shown := mobileEntry{
			ID: e.ID, Date: e.Date, Name: e.Name, Description: orEmpty(e.Description), Direction: string(e.Type),
			Status: "recorded", Amount: e.AmountUSD, OriginalAmount: e.Amount, OriginalCurrency: e.Currency, Fee: e.FeeUSD(),
		}
		if e.IsDraft {
			shown.Status = "draft"
		}
		if e.Category != nil {
			shown.Category = e.Category.Label()
		}
		if e.AccountID != nil {
			shown.Account = names[*e.AccountID]
		} else if e.IsPaidByOwner() {
			shown.Account = "Paid by owner"
		}
		out.Entries = append(out.Entries, shown)
	}

	return nil
}

// fillBooks counts the tax of each month as its expenses. CNSS and the fee belong to a whole quarter, so they're
// only in the quarters.
func (out *mobileLedger) fillBooks(r *web.Request) error {
	b, err := readBooks(r, out.Year)
	if err != nil {
		return err
	}
	out.Currency = models.MAD

	for _, q := range b.Quarters {
		out.Quarters = append(out.Quarters, mobileQuarter{q.Number, q.Revenue, q.Due, q.Profit, q.DueOn, q.Declaration != nil})
		for i := range 3 {
			out.Months[(q.Number-1)*3+i].Locked = q.Declaration != nil
		}
	}

	for i := len(b.Entries) - 1; i >= 0; i-- {
		e := b.Entries[i]
		if e.Pending {
			continue
		}
		m := &out.Months[e.ReceivedOn.Month-1]
		m.Revenue += e.Amount
		m.Expenses += e.Tax
		m.Profit = m.Revenue - m.Expenses
		out.Entries = append(out.Entries, mobileIncome(e))
	}
	for _, e := range b.Waiting {
		out.Waiting = append(out.Waiting, mobileIncome(e))
	}

	return nil
}

func mobileIncome(e entry) mobileEntry {
	shown := mobileEntry{
		ID: e.ID, Date: e.ReceivedOn, Name: e.Name, Description: orEmpty(e.Note), Category: "Income",
		Direction: "in", Status: "recorded", Amount: e.Amount, OriginalAmount: e.Amount, OriginalCurrency: models.MAD,
	}
	if e.ForeignAmount != nil {
		shown.OriginalAmount = *e.ForeignAmount
		shown.OriginalCurrency = models.EUR
		if e.ForeignCurrency != nil {
			shown.OriginalCurrency = *e.ForeignCurrency
		}
	}
	if e.Pending {
		shown.Status = "pending"
	}
	if e.Invoice != nil {
		shown.InvoiceID = &e.Invoice.ID
		shown.Category = "Invoice " + e.Invoice.Number
	}

	return shown
}

func orEmpty(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
