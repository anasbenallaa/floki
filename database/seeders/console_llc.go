package seeders

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// consoleLLC is the export with the accounts and the transactions of the LLC. Every amount in it is above zero, as a
// transaction says by its type if the money came in, went out, or moved between two accounts. A move is two rows, one
// for each account, which are one transaction here.
type consoleLLC struct {
	Accounts []struct {
		ID                   int64      `json:"id"`
		Name                 string     `json:"name"`
		Type                 string     `json:"type"`
		Group                *string    `json:"group"`
		Currency             string     `json:"currency"`
		OpeningBalance       Cents      `json:"opening_balance"`
		OpeningDate          *date.Date `json:"opening_date"`
		IsActive             bool       `json:"is_active"`
		LastStatementBalance *Cents     `json:"last_statement_balance"`
		LastStatementDate    *date.Date `json:"last_statement_date"`
		IsOwnerPaid          bool       `json:"is_owner_paid"`
	} `json:"accounts"`
	Transactions []consoleTransaction `json:"transactions"`
}

type consoleTransaction struct {
	ID        int64     `json:"id"`
	Date      date.Date `json:"date"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	AccountID int64     `json:"account_id"`
	Currency  string    `json:"currency"`
	Amount    Cents     `json:"amount"`
	FeeAmount Cents     `json:"fee_amount"`
	// FXRateUSD is what one unit of the currency was worth in dollars, and FXRateMAD what a dollar was worth in dirhams.
	FXRateUSD         float64 `json:"fx_rate_usd"`
	FXRateMAD         float64 `json:"fx_rate_mad"`
	CategoryName      *string `json:"category_name"`
	ClientID          *int64  `json:"client_id"`
	Counterparty      *string `json:"counterparty"`
	Description       *string `json:"description"`
	Note              *string `json:"note"`
	TransferPairID    *int64  `json:"transfer_pair_id"`
	TransferDirection *string `json:"transfer_direction"`
}

// consoleCategories are the categories of the export by their names, and what they are here.
var consoleCategories = map[string]models.Category{
	"Client revenue":           models.ClientRevenue,
	"Other income":             models.OtherIncome,
	"Rewards":                  models.Rewards,
	"Software & SaaS":          models.Software,
	"Hosting & infrastructure": models.Hosting,
	"Contractors":              models.ContractServices,
	"Marketing":                models.Marketing,
	"Bank & payment fees":      models.BankFees,
	"Utilities":                models.Utilities,
	"Other expense":            models.General,
	"Owner contribution":       models.OwnerContribution,
	"Owner distribution":       models.OwnerWithdrawal,
}

const consoleTransactionKind = "console.llc_transaction"

// consoleLLCSeeder adds the accounts that the LLC doesn't have yet, by their name, and its transactions, which are
// added once. It fills in the expenses of the LLC with the money that went out, and locks the months that were locked.
func consoleLLCSeeder(ctx context.Context) error {
	if _, err := seededUser(ctx); err != nil {
		return err
	}

	var data consoleLLC
	if found, err := readConsole(ctx, consoleLLCFile, &data); err != nil || !found {
		return err
	}

	organization, err := llc(ctx)
	if err != nil {
		return err
	}

	// Clients are optional, as the transactions say who paid without them.
	var income consoleIncome
	if _, err := readConsole(ctx, consoleIncomeFile, &income); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := fillInConsoleCompany(ctx, &organization); err != nil {
			return err
		}

		clients, err := saveConsoleClients(ctx, income)
		if err != nil {
			return err
		}

		accounts, err := saveConsoleAccounts(ctx, &organization, data)
		if err != nil {
			return err
		}

		transactions, err := consoleTransactions(data, accounts, clients)
		if err != nil {
			return err
		}

		for _, entry := range transactions {
			if err := saveConsoleTransaction(ctx, &organization, entry.sourceID, entry.transaction); err != nil {
				return err
			}
		}

		if err := lockConsoleMonths(ctx, &organization, data.Transactions); err != nil {
			return err
		}

		years, err := consoleLLCExpenses(transactions)
		if err != nil {
			return err
		}

		return addExpenseLines(ctx, &organization, years)
	})
}

// saveConsoleAccounts returns the accounts of the LLC by their ID in the export. The one for what the owner paid
// personally isn't an account here, and has none.
func saveConsoleAccounts(ctx context.Context, organization *models.Organization, data consoleLLC) (map[int64]*models.Account, error) {
	accounts := map[int64]*models.Account{}

	for _, source := range data.Accounts {
		if source.IsOwnerPaid {
			accounts[source.ID] = nil

			continue
		}

		account, err := model.Related[models.Account](organization, "accounts").WhereEq("name", source.Name).First(ctx)
		switch {
		case err == nil:
			if account.Currency != source.Currency {
				return nil, fmt.Errorf("account %q is in %s, but the export has it in %s", source.Name, account.Currency, source.Currency)
			}
		case db.IsNotFound(err):
			if account, err = newConsoleAccount(source.Name, source.Type, source.Group, source.Currency); err != nil {
				return nil, err
			}

			account.OpeningBalance = int64(source.OpeningBalance)
			account.OpenedOn = source.OpeningDate
			account.IsActive = source.IsActive

			if source.LastStatementBalance != nil && source.LastStatementDate != nil {
				balance := int64(*source.LastStatementBalance)
				account.StatementBalance, account.StatementOn = &balance, source.LastStatementDate
			}

			if err := model.CreateRelated(ctx, organization, "accounts", &account); err != nil {
				return nil, err
			}
		default:
			return nil, err
		}

		accounts[source.ID] = &account
	}

	return accounts, nil
}

func newConsoleAccount(name, kind string, group *string, currency string) (models.Account, error) {
	account := models.Account{Name: name, Currency: currency}

	switch kind {
	case "bank":
		account.Type = models.BankAccount
	case "payment_processor":
		account.Type = models.PaymentProcessor
	default:
		return account, fmt.Errorf("account %q has the type %q", name, kind)
	}

	if !slices.Contains(models.AccountCurrencies, currency) {
		return account, fmt.Errorf("account %q is in %s", name, currency)
	}

	if group != nil && slices.Contains(models.AccountProviders, models.AccountProvider(*group)) {
		provider := models.AccountProvider(*group)
		account.Provider = &provider
	}

	return account, nil
}

type consoleMove struct {
	sourceID    int64
	transaction models.Transaction
}

// consoleTransactions are the transactions to add, by the order of their days.
func consoleTransactions(data consoleLLC, accounts map[int64]*models.Account, clients map[int64]int64) ([]consoleMove, error) {
	byID := map[int64]consoleTransaction{}
	for _, source := range data.Transactions {
		byID[source.ID] = source
	}

	var entries []consoleMove

	for _, source := range data.Transactions {
		if source.Type == string(models.Transfer) && deref(source.TransferDirection) != "out" {
			continue
		}

		if source.FeeAmount < 0 || source.Amount <= 0 {
			return nil, fmt.Errorf("transaction %d has an amount below zero", source.ID)
		}

		transaction := models.Transaction{
			Type:        models.TransactionType(source.Type),
			Date:        source.Date,
			Currency:    source.Currency,
			Amount:      int64(source.Amount),
			Fee:         int64(source.FeeAmount),
			USDRate:     source.FXRateUSD,
			MADRate:     source.FXRateMAD,
			Description: blank(source.Description),
			Note:        blank(source.Note),
			IsDraft:     source.Status == "draft",
		}

		account, ok := accounts[source.AccountID]
		if !ok {
			return nil, fmt.Errorf("transaction %d is in the account %d, which isn't in the export", source.ID, source.AccountID)
		}

		if account != nil {
			transaction.AccountID = &account.ID

			if account.Currency != source.Currency {
				return nil, fmt.Errorf("transaction %d is in %s, but its account is in %s", source.ID, source.Currency, account.Currency)
			}
		}

		switch transaction.Type {
		case models.Transfer:
			into, ok := byID[deref(source.TransferPairID)]
			if !ok || deref(into.TransferDirection) != "in" || account == nil {
				return nil, fmt.Errorf("transfer %d doesn't have its other row", source.ID)
			}

			to, ok := accounts[into.AccountID]
			if !ok || to == nil {
				return nil, fmt.Errorf("transfer %d goes to the account %d, which isn't in the export", source.ID, into.AccountID)
			}

			received := int64(into.Amount)
			transaction.ToAccountID, transaction.ToAmount = &to.ID, &received
		case models.MoneyIn, models.MoneyOut:
			category, ok := consoleCategories[deref(source.CategoryName)]
			if !ok {
				return nil, fmt.Errorf("transaction %d has the category %q", source.ID, deref(source.CategoryName))
			}

			if !category.Allows(transaction.Type) {
				return nil, fmt.Errorf("transaction %d has %q, which doesn't go that way", source.ID, category.Label())
			}

			transaction.Category = &category

			if id, ok := clients[deref(source.ClientID)]; ok {
				transaction.ClientID = &id
			} else {
				transaction.Counterparty = blank(source.Counterparty)
			}
		default:
			return nil, fmt.Errorf("transaction %d has the type %q", source.ID, source.Type)
		}

		entries = append(entries, consoleMove{sourceID: source.ID, transaction: transaction})
	}

	slices.SortStableFunc(entries, func(a, b consoleMove) int {
		if a.transaction.Date != b.transaction.Date {
			if a.transaction.Date.Before(b.transaction.Date) {
				return -1
			}

			return 1
		}

		return int(a.sourceID - b.sourceID)
	})

	return entries, nil
}

// saveConsoleTransaction adds the transaction unless it was added before and is still there.
func saveConsoleTransaction(ctx context.Context, organization *models.Organization, sourceID int64, transaction models.Transaction) error {
	id, found, err := recorded(ctx, organization, consoleTransactionKind, sourceID)
	if err != nil {
		return err
	}

	if found {
		exists, err := model.Related[models.Transaction](organization, "transactions").WhereEq("id", id).Exists(ctx)
		if err != nil || exists {
			return err
		}
	}

	if err := model.CreateRelated(ctx, organization, "transactions", &transaction); err != nil {
		return err
	}

	return record(ctx, organization, consoleTransactionKind, sourceID, transaction.ID)
}

// lockConsoleMonths locks the months where every transaction was locked.
func lockConsoleMonths(ctx context.Context, organization *models.Organization, transactions []consoleTransaction) error {
	type month struct{ year, month int }

	locked := map[month]bool{}
	for _, source := range transactions {
		key := month{source.Date.Year, int(source.Date.Month)}
		isLocked, seen := locked[key]
		locked[key] = (isLocked || !seen) && source.Status == "locked"
	}

	for key, isLocked := range locked {
		if !isLocked {
			continue
		}

		_, _, err := model.FirstOrCreate[models.LockedMonth](ctx,
			db.Values{"organization_id": organization.ID, "year": key.year, "month": key.month}, nil)
		if err != nil {
			return err
		}
	}

	return nil
}

// consoleLLCExpenses are the lines of the LLC's expenses, with a line for each category of the money that went out, and
// the amount in cents of a dollar for each month. What went to the owner isn't an expense.
func consoleLLCExpenses(entries []consoleMove) (map[int][]models.ExpenseLine, error) {
	years := map[int][]models.ExpenseLine{}

	for _, entry := range entries {
		t := entry.transaction
		if t.Type != models.MoneyOut || t.IsDraft || t.Category == nil || t.Category.Details().Kind != models.ExpenseCategory {
			continue
		}

		i := slices.IndexFunc(years[t.Date.Year], func(l models.ExpenseLine) bool { return l.ID == "console-llc-"+string(*t.Category) })
		if i < 0 {
			years[t.Date.Year] = append(years[t.Date.Year], models.ExpenseLine{
				ID:      "console-llc-" + string(*t.Category),
				Type:    models.VariableExpense,
				Name:    t.Category.Label(),
				Amounts: make([]int64, 12),
			})
			i = len(years[t.Date.Year]) - 1
		}

		years[t.Date.Year][i].Amounts[int(t.Date.Month)-1] += t.AmountUSD() + t.FeeUSD()
	}

	for _, lines := range years {
		slices.SortFunc(lines, func(a, b models.ExpenseLine) int {
			return slices.IndexFunc(models.Categories, func(c models.CategoryDetails) bool { return "console-llc-"+string(c.Value) == a.ID }) -
				slices.IndexFunc(models.Categories, func(c models.CategoryDetails) bool { return "console-llc-"+string(c.Value) == b.ID })
		})
	}

	return years, nil
}

func deref[T any](value *T) (zero T) {
	if value == nil {
		return zero
	}

	return *value
}

// fillInConsoleCompany sets when the company was formed and its ID in Wyoming, when the settings don't have them yet,
// so the filings have their deadlines.
func fillInConsoleCompany(ctx context.Context, organization *models.Organization) error {
	values := db.Values{}
	if organization.FormedOn == nil {
		values["formed_on"] = date.Date{Year: 2026, Month: time.September, Day: 16}
	}
	if organization.WyomingFilingID == nil {
		values["wyoming_filing_id"] = "2026-002082558"
	}

	if len(values) == 0 {
		return nil
	}

	return model.Update(ctx, organization, values)
}
