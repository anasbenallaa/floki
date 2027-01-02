package incomes

import (
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// ledger has the LLC's transactions of a year, with what they come to in cents of a dollar.
type ledger struct {
	// Quarter is the one to show first.
	Quarter int           `json:"quarter"`
	Entries []ledgerEntry `json:"entries"`
	Months  [12]totals    `json:"months"`
	// Before has the last year to compare this one with, if it had any transactions.
	Before *ledgerBefore `json:"before"`
	// ProfitMAD is the profit in cents of a dirham, at the rate of each transaction's day.
	ProfitMAD     int64         `json:"profitMAD"`
	ProfitAndLoss profitAndLoss `json:"profitAndLoss"`
	// Owner has what went between the company and its owner, which Form 5472 reports.
	Owner        []line                   `json:"owner"`
	LockedMonths []int                    `json:"lockedMonths"`
	Accounts     []actions.AccountBalance `json:"accounts"`
	Categories   []models.CategoryDetails `json:"categories"`
	Currencies   []string                 `json:"currencies"`
	Clients      []client                 `json:"clients"`
	// Filings are missing until the settings say when the company was formed.
	Filings  []models.NextFiling `json:"filings"`
	FormedOn *date.Date          `json:"formedOn"`
	// LastRates are of the latest transactions, to start new ones with.
	LastRates lastRates `json:"lastRates"`
	// Wise is missing unless an account of the company is with Wise.
	Wise *wiseStatus `json:"wise"`
	// Stripe is missing unless an account of the company is with Stripe.
	Stripe *stripeStatus `json:"stripe"`
}

type syncEntry[T any] struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	EventID   string    `json:"eventId,omitempty"`
	Report    T         `json:"report"`
}

type wiseStatus struct {
	Connected bool `json:"connected"`
	// SyncedAt and Report are of the last sync, if there was one.
	SyncedAt *time.Time                     `json:"syncedAt"`
	Report   *models.WiseReport             `json:"report"`
	History  []syncEntry[models.WiseReport] `json:"history,omitempty"`
}

type stripeStatus struct {
	Connected bool `json:"connected"`
	HasAPIKey bool `json:"hasApiKey"`
	// LastEventAt and Report are of the last webhook event, if there was one.
	LastEventAt *time.Time           `json:"lastEventAt"`
	Report      *models.StripeReport `json:"report"`
	// OpenDrafts counts draft transactions currently waiting for a category on the Stripe account.
	OpenDrafts int                              `json:"openDrafts"`
	History    []syncEntry[models.StripeReport] `json:"history,omitempty"`
}

type ledgerEntry struct {
	models.Transaction
	// Name is who paid or got paid.
	Name      string `json:"name"`
	AmountUSD int64  `json:"amount_usd"`
}

type totals struct {
	Revenue  int64 `json:"revenue"`
	Expenses int64 `json:"expenses"`
	Profit   int64 `json:"profit"`
	// Withdrawals is what the owner took out of the company.
	Withdrawals int64 `json:"withdrawals"`
}

func (t *totals) add(transaction models.Transaction) {
	t.Revenue += transaction.Revenue()
	t.Expenses += transaction.Expenses()
	t.Profit += transaction.Profit()

	if category, amount := transaction.OwnerMoney(); category == models.OwnerWithdrawal {
		t.Withdrawals += amount
	}
}

type ledgerBefore struct {
	Months [12]totals `json:"months"`
	// SoFar is without what happened later than on the same day as today.
	SoFar totals `json:"soFar"`
}

type profitAndLoss struct {
	Revenue  []line `json:"revenue"`
	Expenses []line `json:"expenses"`
}

type line struct {
	Category models.Category `json:"category"`
	Label    string          `json:"label"`
	Amount   int64           `json:"amount"`
}

type lastRates struct {
	// MAD is what a dollar was worth in dirhams.
	MAD *float64 `json:"mad"`
	// USD has what one unit of each currency was worth in dollars.
	USD map[string]float64 `json:"usd"`
}

func readLedger(r *web.Request, year int) (l ledger, err error) {
	organization, err := actions.FindOrganization(r, models.LLC)
	if err != nil {
		return l, err
	}

	transactions, err := model.Related[models.Transaction](&organization, "transactions").
		With("client").
		OrderByDesc("date").OrderByDesc("id").
		Get(r)
	if err != nil {
		return l, err
	}

	if l.Accounts, err = actions.FindAccounts(r, &organization); err != nil {
		return l, err
	}

	locked, err := model.Related[models.LockedMonth](&organization, "locked_months").WhereEq("year", year).Get(r)
	if err != nil {
		return l, err
	}

	filings, err := model.Related[models.Filing](&organization, "filings").Get(r)
	if err != nil {
		return l, err
	}

	l.Clients, err = model.Related[models.Client](models.CurrentUser(r), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name").
		Get[client](r)
	if err != nil {
		return l, err
	}

	filters := Filters{Quarter: 4}
	if today := date.Today(r); year == today.Year {
		filters.Quarter = models.QuarterOf(today)
	}
	if err := r.QueryInto(&filters); err != nil {
		return l, err
	}

	if l.Wise, err = readWiseStatus(r, &organization, l.Accounts); err != nil {
		return l, err
	}
	if l.Stripe, err = readStripeStatus(r, &organization, l.Accounts, transactions); err != nil {
		return l, err
	}

	l.Quarter = filters.Quarter
	l.Entries = []ledgerEntry{}
	l.LockedMonths = []int{}
	l.Categories = models.Categories
	l.Currencies = models.TransactionCurrencies
	l.Filings = models.NextFilings(organization, filings)
	l.FormedOn = organization.FormedOn
	l.LastRates = lastRatesOf(transactions)

	for _, month := range locked {
		l.LockedMonths = append(l.LockedMonths, month.Month)
	}

	sameDay := date.Today(r).AddYears(-1)
	var before ledgerBefore
	hasBefore := false

	for _, transaction := range transactions {
		switch transaction.Date.Year {
		case year:
			l.Entries = append(l.Entries, ledgerEntry{
				Transaction: transaction,
				Name:        transaction.Name(),
				AmountUSD:   transaction.AmountUSD(),
			})
			l.Months[transaction.Date.Month-1].add(transaction)
			l.ProfitMAD += transaction.ProfitMAD()
		case year - 1:
			hasBefore = true
			before.Months[transaction.Date.Month-1].add(transaction)
			if !transaction.Date.After(sameDay) {
				before.SoFar.add(transaction)
			}
		}
	}

	if hasBefore {
		l.Before = &before
	}

	l.ProfitAndLoss, l.Owner = summarize(l.Entries)

	return l, nil
}

// summarize has the profit and loss by category, and what went between the company and its owner.
func summarize(entries []ledgerEntry) (profitAndLoss, []line) {
	amounts := map[models.Category]int64{}
	for _, entry := range entries {
		transaction := entry.Transaction
		if transaction.IsDraft {
			continue
		}

		amounts[models.BankFees] += transaction.FeeUSD()
		if transaction.Category != nil {
			amounts[*transaction.Category] += transaction.Revenue() + transaction.Expenses() - transaction.FeeUSD()
		}

		// The owner's categories have none of either, and an expense that the owner paid is money that they put in...
		if category, amount := transaction.OwnerMoney(); amount != 0 {
			amounts[category] += amount
		}
	}

	summary := profitAndLoss{Revenue: []line{}, Expenses: []line{}}
	owner := []line{}

	for _, category := range models.Categories {
		line := line{Category: category.Value, Label: category.Label, Amount: amounts[category.Value]}

		switch category.Kind {
		case models.IncomeCategory:
			if line.Amount != 0 {
				summary.Revenue = append(summary.Revenue, line)
			}
		case models.ExpenseCategory:
			if line.Amount != 0 {
				summary.Expenses = append(summary.Expenses, line)
			}
		case models.OwnerCategory:
			owner = append(owner, line)
		}
	}

	return summary, owner
}

// lastRatesOf takes transactions that start with the latest.
func lastRatesOf(transactions []models.Transaction) lastRates {
	rates := lastRates{USD: map[string]float64{}}

	for _, transaction := range transactions {
		if rates.MAD == nil {
			rates.MAD = &transaction.MADRate
		}

		if _, ok := rates.USD[transaction.Currency]; !ok {
			rates.USD[transaction.Currency] = transaction.USDRate
		}
	}

	return rates
}

func readWiseStatus(r *web.Request, organization *models.Organization, accounts []actions.AccountBalance) (*wiseStatus, error) {
	if !slices.ContainsFunc(accounts, func(a actions.AccountBalance) bool { return a.Provider != nil && *a.Provider == models.Wise }) {
		return nil, nil
	}

	status := &wiseStatus{Connected: services.From(r).Wise.IsConnected()}
	last, err := model.Related[models.WiseSync](organization, "wise_syncs").OrderByDesc("id").Limit(10).Get(r)
	if err != nil || len(last) == 0 {
		return status, err
	}

	status.SyncedAt = &last[0].CreatedAt

	for _, sync := range last {
		var report models.WiseReport
		if err := json.Unmarshal([]byte(sync.Report), &report); err != nil {
			return status, err
		}
		status.History = append(status.History, syncEntry[models.WiseReport]{ID: sync.ID, CreatedAt: sync.CreatedAt, Report: report})
	}
	status.Report = &status.History[0].Report

	return status, nil
}

func readStripeStatus(r *web.Request, organization *models.Organization, accounts []actions.AccountBalance, transactions []models.Transaction) (*stripeStatus, error) {
	index := slices.IndexFunc(accounts, func(a actions.AccountBalance) bool { return a.Provider != nil && *a.Provider == models.Stripe })
	if index < 0 {
		return nil, nil
	}

	client := services.From(r).Stripe
	status := &stripeStatus{
		Connected: client.IsConnected(),
		HasAPIKey: client.HasAPIKey(),
	}

	stripeAccountID := accounts[index].ID
	for _, transaction := range transactions {
		if transaction.IsDraft && transaction.AccountID != nil && *transaction.AccountID == stripeAccountID {
			status.OpenDrafts++
		}
	}

	last, err := model.Related[models.StripeSync](organization, "stripe_syncs").OrderByDesc("id").Limit(10).Get(r)
	if err != nil || len(last) == 0 {
		return status, err
	}

	status.LastEventAt = &last[0].CreatedAt

	for _, sync := range last {
		var report models.StripeReport
		if err := json.Unmarshal([]byte(sync.Report), &report); err != nil {
			return status, err
		}
		status.History = append(status.History, syncEntry[models.StripeReport]{
			ID: sync.ID, CreatedAt: sync.CreatedAt, EventID: sync.EventID, Report: report,
		})
	}
	status.Report = &status.History[0].Report

	return status, nil
}
