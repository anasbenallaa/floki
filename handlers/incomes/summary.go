package incomes

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// The summaries count the same way as the pages of the income do, for the MCP server.

type Totals = totals

type Line = line

type LLCSummary struct {
	Months  [12]Totals
	Year    Totals
	Revenue []Line
	// Expenses are by category, and Owner is what went between the company and its owner.
	Expenses []Line
	Owner    []Line
	// ProfitMAD is in cents of a dirham.
	ProfitMAD int64
	Drafts    int
}

func SummarizeLLC(transactions []models.Transaction, year int) LLCSummary {
	var summary LLCSummary
	var entries []ledgerEntry

	for _, transaction := range transactions {
		if transaction.Date.Year != year {
			continue
		}

		entries = append(entries, ledgerEntry{Transaction: transaction})
		summary.Months[transaction.Date.Month-1].add(transaction)
		summary.Year.add(transaction)
		summary.ProfitMAD += transaction.ProfitMAD()
		if transaction.IsDraft {
			summary.Drafts++
		}
	}

	profitAndLoss, owner := summarize(entries)
	summary.Revenue, summary.Expenses, summary.Owner = profitAndLoss.Revenue, profitAndLoss.Expenses, owner

	return summary
}

type SelfEmployedSummary struct {
	Quarters []models.Quarter
	// Waiting is the income in euros of any year that the bank didn't credit yet, which is in none of the quarters.
	Waiting []models.Income
}

func SummarizeSelfEmployed(ctx context.Context, organization *models.Organization, year int) (summary SelfEmployedSummary, err error) {
	incomes, err := incomesOf(ctx, organization, year)
	if err != nil {
		return summary, err
	}

	declarations, err := model.Related[models.Declaration](organization, "declarations").WhereEq("year", year).Get(ctx)
	if err != nil {
		return summary, err
	}

	summary.Quarters = quartersOf(year, incomes, declarations)
	summary.Waiting, err = model.Related[models.Income](organization, "incomes").
		With("client").
		WhereNotNull("foreign_amount").WhereNull("converted_on").
		OrderBy("received_on").OrderBy("id").
		Get(ctx)

	return summary, err
}
