package mcpservers

import (
	"slices"
	"strings"
	"time"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/handlers/incomes"
	"app/models"
)

var organizationTypes = []string{string(models.LLC), string(models.SelfEmployed)}

type account struct {
	ID       int64                   `json:"id"`
	Name     string                  `json:"name"`
	Type     models.AccountType      `json:"type"`
	Provider *models.AccountProvider `json:"provider"`
	Currency string                  `json:"currency"`
	Balance  float64                 `json:"balance"`
	IsActive bool                    `json:"is_active"`
}

func accountsOf(r *mcp.Request) ([]account, *models.Organization, error) {
	llc, ok, err := organization(r, models.LLC)
	if err != nil || !ok {
		return []account{}, nil, err
	}

	found, err := actions.FindAccounts(r, &llc)
	if err != nil {
		return nil, nil, err
	}

	accounts := make([]account, len(found))
	for i, a := range found {
		accounts[i] = account{
			ID: a.ID, Name: a.Name, Type: a.Type, Provider: a.Provider, Currency: a.Currency,
			Balance: money(a.Balance), IsActive: a.IsActive,
		}
	}

	return accounts, &llc, nil
}

type ListAccounts struct{ readOnly }

func (ListAccounts) Description() string {
	return "Lists the LLC's accounts with their balances, each in its own currency."
}

func (ListAccounts) Schema() mcp.Schema { return object(map[string]any{}) }

func (ListAccounts) Handle(r *mcp.Request) (*mcp.Response, error) {
	accounts, _, err := accountsOf(r)
	if err != nil {
		return nil, err
	}

	return mcp.Structured(map[string]any{"accounts": accounts}), nil
}

type ListOptions struct{ readOnly }

func (ListOptions) Description() string {
	return "Gets what a new transaction can be made of: accounts, categories, currencies, today's date and the " +
		"locked months."
}

func (ListOptions) Schema() mcp.Schema { return object(map[string]any{}) }

func (ListOptions) Handle(r *mcp.Request) (*mcp.Response, error) {
	accounts, llc, err := accountsOf(r)
	if err != nil {
		return nil, err
	}

	locked := []string{}
	if llc != nil {
		months, err := model.Related[models.LockedMonth](llc, "locked_months").OrderBy("year").OrderBy("month").Get(r)
		if err != nil {
			return nil, err
		}

		for _, month := range months {
			locked = append(locked, (date.Date{Year: month.Year, Month: time.Month(month.Month), Day: 1}).Format("2006-01"))
		}
	}

	return mcp.Structured(map[string]any{
		"today":         date.Today(r),
		"accounts":      accounts,
		"categories":    models.Categories,
		"currencies":    models.TransactionCurrencies,
		"locked_months": locked,
	}), nil
}

type RevenueSummary struct{ readOnly }

func (RevenueSummary) Description() string {
	return "Sums up a year. For the LLC: revenue, expenses, profit and the owner's money in US dollars, by month " +
		"and by category, without drafts. For self-employed: revenue by quarter in dirhams, with the tax and " +
		"contributions due, and the income in euros that's still waiting for the bank."
}

func (RevenueSummary) Schema() mcp.Schema {
	return object(map[string]any{
		"organization": text("llc or self-employed.", organizationTypes...),
		"year":         property("integer", "This year by default."),
	}, "organization")
}

type totals struct {
	Month       int     `json:"month,omitzero"`
	Revenue     float64 `json:"revenue"`
	Expenses    float64 `json:"expenses"`
	Profit      float64 `json:"profit"`
	Withdrawals float64 `json:"withdrawals"`
}

func totalsOf(month int, t incomes.Totals) totals {
	return totals{month, money(t.Revenue), money(t.Expenses), money(t.Profit), money(t.Withdrawals)}
}

type categoryTotal struct {
	Category models.Category `json:"category"`
	Label    string          `json:"label"`
	Amount   float64         `json:"amount"`
}

func byCategory(lines []incomes.Line) []categoryTotal {
	totals := make([]categoryTotal, len(lines))
	for i, line := range lines {
		totals[i] = categoryTotal{line.Category, line.Label, money(line.Amount)}
	}

	return totals
}

type quarter struct {
	Quarter  int       `json:"quarter"`
	Revenue  float64   `json:"revenue"`
	Tax      float64   `json:"tax"`
	CNSS     float64   `json:"cnss"`
	Fee      float64   `json:"fee"`
	Due      float64   `json:"due"`
	Profit   float64   `json:"profit"`
	DueOn    date.Date `json:"due_on"`
	Declared bool      `json:"declared"`
}

type waiting struct {
	Name     string    `json:"name"`
	Amount   float64   `json:"amount"`
	Currency string    `json:"currency"`
	Date     date.Date `json:"date"`
}

func (RevenueSummary) Handle(r *mcp.Request) (*mcp.Response, error) {
	input, err := r.Bind[struct {
		Organization models.OrganizationType `json:"organization"`
		Year         int                     `json:"year"`
	}]()
	if err != nil {
		return nil, err
	}
	if input.Year == 0 {
		input.Year = date.Today(r).Year
	}

	result := map[string]any{"organization": input.Organization, "year": input.Year}

	found, ok, err := organization(r, input.Organization)
	if err != nil {
		return nil, err
	}

	if input.Organization == models.LLC {
		all, err := llcTransactions(r)
		if err != nil {
			return nil, err
		}

		summary := incomes.SummarizeLLC(all, input.Year)
		months := make([]totals, len(summary.Months))
		for i, month := range summary.Months {
			months[i] = totalsOf(i+1, month)
		}

		result["currency"] = "USD"
		result["totals"] = totalsOf(0, summary.Year)
		result["profit_mad"] = money(summary.ProfitMAD)
		result["months"] = months
		result["revenue_by_category"] = byCategory(summary.Revenue)
		result["expenses_by_category"] = byCategory(summary.Expenses)
		result["owner"] = byCategory(summary.Owner)
		result["drafts_left_out"] = summary.Drafts

		return mcp.Structured(result), nil
	}

	var summary incomes.SelfEmployedSummary
	if ok {
		if summary, err = incomes.SummarizeSelfEmployed(r, &found, input.Year); err != nil {
			return nil, err
		}
	}

	var revenue int64
	quarters := []quarter{}
	for _, q := range summary.Quarters {
		revenue += q.Revenue
		quarters = append(quarters, quarter{
			q.Number, money(q.Revenue), money(q.Tax), money(q.CNSS), money(q.Fee), money(q.Due), money(q.Profit),
			q.DueOn, q.Declaration != nil,
		})
	}

	pending := []waiting{}
	for _, income := range summary.Waiting {
		pending = append(pending, waiting{income.Name(), money(deref(income.ForeignAmount)), deref(income.ForeignCurrency), income.ReceivedOn})
	}

	result["currency"] = "MAD"
	result["revenue"] = money(revenue)
	result["quarters"] = quarters
	result["waiting_for_bank"] = pending

	return mcp.Structured(result), nil
}

type ListClients struct{ readOnly }

func (ListClients) Description() string {
	return "Lists the saved clients."
}

func (ListClients) Schema() mcp.Schema {
	return object(map[string]any{"search": text("Words in the name.")})
}

func (ListClients) Handle(r *mcp.Request) (*mcp.Response, error) {
	found, err := model.Related[models.Client](models.CurrentUser(r), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	search := strings.ToLower(r.String("search"))
	found = slices.DeleteFunc(found, func(c models.Client) bool { return !strings.Contains(strings.ToLower(c.Name), search) })

	return mcp.Structured(map[string]any{"clients": append([]models.Client{}, found...)}), nil
}

type ListExpenses struct{ readOnly }

func (ListExpenses) Description() string {
	return "Gets the expense sheet of a year: the planned fixed and variable costs, by month from January to " +
		"December, in dirhams for self-employed. What the LLC really spent is in list-transactions."
}

func (ListExpenses) Schema() mcp.Schema {
	return object(map[string]any{
		"organization": text("self-employed by default.", organizationTypes...),
		"year":         property("integer", "This year by default."),
	})
}

type expense struct {
	Name   string                 `json:"name"`
	Type   models.ExpenseLineType `json:"type"`
	Months []float64              `json:"months"`
}

func (ListExpenses) Handle(r *mcp.Request) (*mcp.Response, error) {
	input, err := r.Bind[struct {
		Organization models.OrganizationType `json:"organization"`
		Year         int                     `json:"year"`
	}]()
	if err != nil {
		return nil, err
	}
	if input.Organization == "" {
		input.Organization = models.SelfEmployed
	}
	if input.Year == 0 {
		input.Year = date.Today(r).Year
	}

	lines := []expense{}
	found, ok, err := organization(r, input.Organization)
	if err != nil {
		return nil, err
	}

	if ok {
		sheets, err := model.Related[models.ExpenseSheet](&found, "expense_sheets").WhereEq("year", input.Year).Get(r)
		if err != nil {
			return nil, err
		}

		for _, sheet := range sheets {
			for _, line := range sheet.Lines.V {
				months := make([]float64, len(line.Amounts))
				for i, amount := range line.Amounts {
					months[i] = money(amount)
				}
				lines = append(lines, expense{line.Name, line.Type, months})
			}
		}
	}

	return mcp.Structured(map[string]any{"organization": input.Organization, "year": input.Year, "expenses": lines}), nil
}
