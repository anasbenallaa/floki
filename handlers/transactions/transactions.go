package transactions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SaveTransaction struct {
	Type      models.TransactionType `json:"type"`
	Date      date.Date              `json:"date"`
	AccountID *int64                 `json:"account_id"`
	// Currency is only for an expense that the owner paid personally, as an account has a currency of its own.
	Currency    *string          `json:"currency"`
	Amount      int64            `json:"amount"`
	Fee         int64            `json:"fee"`
	ToAccountID *int64           `json:"to_account_id"`
	ToAmount    *int64           `json:"to_amount"`
	USDRate     *float64         `json:"usd_rate"`
	MADRate     float64          `json:"mad_rate"`
	Category    *models.Category `json:"category"`
	ClientID    *int64           `json:"client_id"`
	// Counterparty is for someone who isn't saved as a client.
	Counterparty *string `json:"counterparty"`
	Description  *string `json:"description"`
	Note         *string `json:"note"`
	IsDraft      bool    `json:"is_draft"`

	organization models.Organization
	accounts     map[int64]models.Account
}

func (f *SaveTransaction) Rules(r *web.Request) (validation.Rules, error) {
	return f.rules(r)
}

func (f *SaveTransaction) rules(ctx context.Context) (validation.Rules, error) {
	var err error
	if f.organization, err = actions.FindOrganization(ctx, models.LLC); err != nil {
		return validation.Rules{}, err
	}

	accounts, err := model.Related[models.Account](&f.organization, "accounts").Get(ctx)
	if err != nil {
		return validation.Rules{}, err
	}

	f.accounts = make(map[int64]models.Account, len(accounts))
	for _, account := range accounts {
		f.accounts[account.ID] = account
	}

	isTransfer := f.Type == models.Transfer
	currency := f.currency()
	isAccount := func(id *int64) validation.Rule {
		return rule.Func(func(ctx context.Context, field validation.Field) error {
			if _, ok := f.accounts[deref(id)]; !ok {
				return field.Fail("Choose one of the company's accounts.")
			}

			return nil
		})
	}

	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.TransactionTypes...)),
		rule.Field(&f.Date, append(actions.PastDay(ctx, "This day hasn't come yet."), f.isOpen())...),
		rule.Field(&f.AccountID,
			rule.When(f.Type != models.MoneyOut, rule.Required),
			isAccount(f.AccountID)).Label("account"),
		rule.Field(&f.Currency,
			rule.When(f.AccountID == nil, rule.Required),
			rule.In(models.TransactionCurrencies...)),
		rule.Field(&f.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
		rule.Field(&f.Fee,
			rule.Between(0, models.MaxAmount),
			rule.When(f.Type == models.MoneyIn, rule.Message(rule.LTE(&f.Amount), "The fee can't be more than the amount."))),
		rule.Field(&f.ToAccountID,
			rule.When(isTransfer, rule.Required),
			isAccount(f.ToAccountID),
			rule.Message(rule.Different(&f.AccountID), "Choose another account than the one it comes from.")).
			Label("account"),
		rule.Field(&f.ToAmount,
			rule.When(isTransfer && f.isExchange(), rule.Required),
			rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")).
			Label("amount received"),
		rule.Field(&f.USDRate,
			rule.When(currency != "USD" && currency != "MAD", rule.Required),
			rule.Message(rule.Between(0.000001, 1_000_000.0), "Write what one "+currency+" is worth in dollars.")).
			Label("rate"),
		rule.Field(&f.MADRate,
			rule.Required,
			rule.Message(rule.Between(0.01, 1_000.0), "Write what a dollar is worth in dirhams, like 9.93.")).
			Label("rate"),
		rule.Field(&f.Category,
			rule.When(!isTransfer && !f.IsDraft, rule.Message(rule.Required, "Choose a category, or save it as a draft.")),
			rule.When(!isTransfer, rule.In(models.CategoryValues()...), f.fitsCategory())),
		rule.Field(&f.ClientID, model.Exists[models.Client]().Where("user_id", models.CurrentUser(ctx).ID)).Label("client"),
		rule.Field(&f.Counterparty, rule.Max(255)).Label("name"),
		rule.Field(&f.Description, rule.Max(255)),
		rule.Field(&f.Note, rule.Max(2000)),
	), nil
}

// fitsCategory checks that the category is for the way that the money went.
func (f *SaveTransaction) fitsCategory() validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		switch category := *f.Category; {
		case !category.Allows(f.Type) && f.Type == models.MoneyIn:
			return field.Fail("This category is for money that goes out.")
		case !category.Allows(f.Type):
			return field.Fail("This category is for money that comes in.")
		case f.AccountID == nil && category.Details().Kind != models.ExpenseCategory:
			return field.Fail("What you pay personally can only be an expense.")
		default:
			return nil
		}
	})
}

// isOpen checks that the day isn't in a month that's locked.
func (f *SaveTransaction) isOpen() validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		locked, err := isLocked(ctx, &f.organization, f.Date)
		if err != nil {
			return err
		}

		if locked {
			return field.Fail("This month is locked. Unlock it to add or move transactions.")
		}

		return nil
	})
}

// currency is the one of the account that the money is in, or the one that the owner paid in.
func (f *SaveTransaction) currency() string {
	if account, ok := f.accounts[deref(f.AccountID)]; ok {
		return account.Currency
	}

	return deref(f.Currency)
}

// isExchange is for a transfer to an account in another currency, where what arrives differs from what was sent.
func (f *SaveTransaction) isExchange() bool {
	account, ok := f.accounts[deref(f.ToAccountID)]

	return ok && account.Currency != f.currency()
}

func (f *SaveTransaction) fill(transaction *models.Transaction) {
	*transaction = models.Transaction{
		ID:             transaction.ID,
		OrganizationID: transaction.OrganizationID,
		CreatedAt:      transaction.CreatedAt,
		Type:           f.Type,
		Date:           f.Date,
		AccountID:      f.AccountID,
		Currency:       f.currency(),
		Amount:         f.Amount,
		Fee:            f.Fee,
		USDRate:        f.usdRate(),
		MADRate:        f.MADRate,
		Description:    f.Description,
		Note:           f.Note,
		IsDraft:        f.IsDraft,
	}

	if f.Type == models.Transfer {
		toAmount := f.Amount
		if f.isExchange() {
			toAmount = *f.ToAmount
		}

		transaction.ToAccountID = f.ToAccountID
		transaction.ToAmount = &toAmount

		return
	}

	transaction.Category = f.Category
	transaction.ClientID = f.ClientID
	if f.ClientID == nil {
		transaction.Counterparty = f.Counterparty
	}
}

func (f *SaveTransaction) usdRate() float64 {
	switch f.currency() {
	case "USD":
		return 1
	case "MAD":
		return 1 / f.MADRate
	default:
		return *f.USDRate
	}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveTransaction]()
	if err != nil {
		return web.Fail(err)
	}

	var transaction models.Transaction
	form.fill(&transaction)

	if err := model.CreateRelated(r, &form.organization, &transaction, "transactions"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Transaction added")

	return redirectTo(transaction.Date)
}

func Update(r *web.Request) *web.Response {
	transaction, err := findOpen(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveTransaction]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&transaction)

	if err := model.Save(r, &transaction); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Transaction saved")

	return redirectTo(transaction.Date)
}

func Destroy(r *web.Request) *web.Response {
	transaction, err := findOpen(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &transaction); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Transaction deleted")

	return redirectTo(transaction.Date)
}

// findOpen returns the transaction of the route, which can't change while its month is locked.
func findOpen(r *web.Request) (models.Transaction, error) {
	transaction, err := model.Related[models.Transaction](models.CurrentUser(r), "transactions").
		With("organization").
		FromRoute(r, "transaction")
	if err != nil {
		return transaction, err
	}

	locked, err := isLocked(r, transaction.Organization, transaction.Date)
	if err != nil {
		return transaction, err
	}

	if locked {
		return transaction, web.Errorf(http.StatusForbidden, "This month is locked.")
	}

	return transaction, nil
}

func isLocked(ctx context.Context, organization *models.Organization, day date.Date) (bool, error) {
	return model.Related[models.LockedMonth](organization, "locked_months").
		WhereEq("year", day.Year).WhereEq("month", int(day.Month)).
		Exists(ctx)
}

// redirectTo shows the quarter that a day is in.
func redirectTo(day date.Date) *web.Response {
	return web.RedirectRoute("income.show",
		"organization", models.LLC, "year", day.Year, "quarter", models.QuarterOf(day))
}

func deref[T any](value *T) (zero T) {
	if value == nil {
		return zero
	}

	return *value
}
