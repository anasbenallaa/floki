package actions

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/exchangerates"
	"app/models"
)

// AccountBalance is an account with what its transactions left in it.
type AccountBalance struct {
	models.Account
	Balance int64 `json:"balance"`
	// StatementDifference is what the last statement says more than the books did on its day.
	StatementDifference *int64 `json:"statement_difference"`
	// HasTransactions keeps it from being deleted, which would change the books.
	HasTransactions bool `json:"has_transactions"`
}

// FindAccounts returns the accounts of an organization with their balances, the active ones first.
func FindAccounts(ctx context.Context, organization *models.Organization) ([]AccountBalance, error) {
	accounts, err := model.Related[models.Account](organization, "accounts").
		OrderByDesc("is_active").OrderByRaw("lower(name)").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	transactions, err := model.Related[models.Transaction](organization, "transactions").Get(ctx)
	if err != nil {
		return nil, err
	}

	balances := make([]AccountBalance, len(accounts))
	for i, account := range accounts {
		balances[i] = AccountBalance{Account: account, Balance: account.BalanceOn(transactions, nil)}

		if account.StatementBalance != nil && account.StatementOn != nil {
			difference := *account.StatementBalance - account.BalanceOn(transactions, account.StatementOn)
			balances[i].StatementDifference = &difference
		}

		balances[i].HasTransactions = slices.ContainsFunc(transactions, func(transaction models.Transaction) bool {
			return isIn(transaction, account.ID)
		})
	}

	return balances, nil
}

func isIn(transaction models.Transaction, accountID int64) bool {
	return transaction.AccountID != nil && *transaction.AccountID == accountID ||
		transaction.ToAccountID != nil && *transaction.ToAccountID == accountID
}

// ExchangeRates has what the currencies are worth in dollars. Without them, only what's shown in dollars is missing.
func ExchangeRates(ctx context.Context) (map[string]float64, error) {
	rates, err := cache.Flexible(ctx, "exchange-rates", 6*time.Hour, 7*24*time.Hour, exchangerates.InDollars)
	if err != nil {
		slog.WarnContext(ctx, "The exchange rates couldn't be read from the European Central Bank.", "error", err)
	}

	return rates, nil
}
