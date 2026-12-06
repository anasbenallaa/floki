package dashboard

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// months has an amount in cents for every month of a year, from January.
type months [12]int64

func (m months) until(month int) (total int64) {
	for _, amount := range m[:month] {
		total += amount
	}

	return total
}

// yearBefore is the last year, to compare this one with.
type yearBefore struct {
	Months months `json:"months"`
	// SoFar is what it had come to on the same day as today.
	SoFar int64 `json:"soFar"`
}

// income is the self-employed revenue of this year, in cents of a dirham.
type income struct {
	Months months `json:"months"`
	// Before is missing when last year had no income.
	Before  *yearBefore     `json:"before"`
	Clients []clientRevenue `json:"clients"`
}

// clientRevenue starts with the client that paid the most.
type clientRevenue struct {
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

// expenses are the self-employed ones of this year, in cents of a dirham.
type expenses struct {
	Lines []models.ExpenseLine `json:"lines"`
	// Loans is what lending and borrowing add to every month.
	Loans  months      `json:"loans"`
	Before *yearBefore `json:"before"`
}

// ledger is the LLC's year, in cents of a dollar.
type ledger struct {
	Revenue  months `json:"revenue"`
	Expenses months `json:"expenses"`
	// ProfitMAD is in cents of a dirham, at the rate of each transaction's day.
	ProfitMAD months `json:"profitMAD"`
	// Before has the profit, which is missing when last year had no transactions.
	Before    *yearBefore `json:"before"`
	BeforeMAD *yearBefore `json:"beforeMAD"`
}

func findIncome(ctx context.Context) (income, error) {
	today := date.Today(ctx)
	sameDay := today.AddYears(-1)

	organization, err := actions.FindOrganization(ctx, models.SelfEmployed)
	if err != nil {
		return income{}, err
	}

	incomes, err := model.Related[models.Income](&organization, "incomes").
		With("client").
		WhereBetween("received_on", date.Date{Year: today.Year - 1, Month: 1, Day: 1}, date.Date{Year: today.Year, Month: 12, Day: 31}).
		Get(ctx)
	if err != nil {
		return income{}, err
	}

	var summary income
	var before yearBefore
	paid := map[string]int64{}

	for _, entry := range incomes {
		month := entry.ReceivedOn.Month - 1

		if entry.ReceivedOn.Year == today.Year {
			summary.Months[month] += entry.Amount
			paid[entry.Name()] += entry.Amount

			continue
		}

		summary.Before = &before
		before.Months[month] += entry.Amount
		if !entry.ReceivedOn.After(sameDay) {
			before.SoFar += entry.Amount
		}
	}

	summary.Clients = []clientRevenue{}
	for name, amount := range paid {
		summary.Clients = append(summary.Clients, clientRevenue{name, amount})
	}
	slices.SortFunc(summary.Clients, func(a, b clientRevenue) int {
		return cmp.Or(cmp.Compare(b.Amount, a.Amount), cmp.Compare(a.Name, b.Name))
	})

	return summary, nil
}

func findExpenses(ctx context.Context) (expenses, error) {
	today := date.Today(ctx)
	month := int(today.Month)

	organization, err := actions.FindOrganization(ctx, models.SelfEmployed)
	if err != nil {
		return expenses{}, err
	}

	sheets, err := model.Related[models.ExpenseSheet](&organization, "expense_sheets").
		WhereIn("year", []int{today.Year - 1, today.Year}).
		Get(ctx)
	if err != nil {
		return expenses{}, err
	}

	summary := expenses{Lines: []models.ExpenseLine{}}
	var before months
	hadSheet := false

	for _, sheet := range sheets {
		if sheet.Year == today.Year {
			summary.Lines = sheet.Lines.V

			continue
		}

		for _, line := range sheet.Lines.V {
			hadSheet = true
			for i, amount := range line.Amounts {
				before[i] += amount
			}
		}
	}

	if summary.Loans, err = loansIn(ctx, today.Year); err != nil {
		return expenses{}, err
	}

	loansBefore, err := loansIn(ctx, today.Year-1)
	if err != nil {
		return expenses{}, err
	}

	if hadSheet || loansBefore != (months{}) {
		for i, amount := range loansBefore {
			before[i] += amount
		}
		summary.Before = &yearBefore{Months: before, SoFar: before.until(month)}
	}

	return summary, nil
}

func findLedger(ctx context.Context) (ledger, error) {
	today := date.Today(ctx)
	sameDay := today.AddYears(-1)

	organization, err := actions.FindOrganization(ctx, models.LLC)
	if err != nil {
		return ledger{}, err
	}

	transactions, err := model.Related[models.Transaction](&organization, "transactions").
		WhereBetween("date", date.Date{Year: today.Year - 1, Month: 1, Day: 1}, date.Date{Year: today.Year, Month: 12, Day: 31}).
		Get(ctx)
	if err != nil {
		return ledger{}, err
	}

	var summary ledger
	var before, beforeMAD yearBefore

	for _, transaction := range transactions {
		month := transaction.Date.Month - 1

		if transaction.Date.Year == today.Year {
			summary.Revenue[month] += transaction.Revenue()
			summary.Expenses[month] += transaction.Expenses()
			summary.ProfitMAD[month] += transaction.ProfitMAD()

			continue
		}

		summary.Before, summary.BeforeMAD = &before, &beforeMAD
		before.Months[month] += transaction.Profit()
		beforeMAD.Months[month] += transaction.ProfitMAD()
		if !transaction.Date.After(sameDay) {
			before.SoFar += transaction.Profit()
			beforeMAD.SoFar += transaction.ProfitMAD()
		}
	}

	return summary, nil
}

// loansIn adds up what lending and borrowing cost in every month.
func loansIn(ctx context.Context, year int) (months, error) {
	var total months

	byType, err := actions.LoanExpenses(ctx, year)
	if err != nil {
		return total, err
	}

	for _, amounts := range byType {
		for i, amount := range amounts {
			total[i] += amount
		}
	}

	return total, nil
}
