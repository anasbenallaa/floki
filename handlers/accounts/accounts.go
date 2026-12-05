package accounts

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SaveAccount struct {
	Name             string                  `json:"name"`
	Type             models.AccountType      `json:"type"`
	Provider         *models.AccountProvider `json:"provider"`
	Currency         string                  `json:"currency"`
	OpeningBalance   int64                   `json:"opening_balance"`
	OpenedOn         *date.Date              `json:"opened_on"`
	StatementBalance *int64                  `json:"statement_balance"`
	StatementOn      *date.Date              `json:"statement_on"`
	IsActive         bool                    `json:"is_active"`
}

func (f *SaveAccount) Rules() validation.Rules {
	const invalidAmount = "Write an amount like 1,250.50."

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In(models.AccountTypes...)),
		rule.Field(&f.Provider, rule.In(models.AccountProviders...)),
		rule.Field(&f.Currency, rule.Required, rule.In(models.AccountCurrencies...)),
		rule.Field(&f.OpeningBalance, rule.Between(-models.MaxAmount, models.MaxAmount)).Invalid(invalidAmount),
		rule.Field(&f.OpenedOn).Label("opening date"),
		rule.Field(&f.StatementBalance,
			rule.When(f.StatementOn != nil, rule.Required),
			rule.Between(-models.MaxAmount, models.MaxAmount)).Invalid(invalidAmount),
		rule.Field(&f.StatementOn,
			rule.When(f.StatementBalance != nil, rule.Required),
			rule.When(f.OpenedOn != nil, rule.AfterOrEqual(&f.OpenedOn))).Label("statement date"),
	)
}

func (f *SaveAccount) fill(account *models.Account) {
	account.Name = f.Name
	account.Type = f.Type
	account.Provider = f.Provider
	account.Currency = f.Currency
	account.OpeningBalance = f.OpeningBalance
	account.OpenedOn = f.OpenedOn
	account.StatementBalance = f.StatementBalance
	account.StatementOn = f.StatementOn
	account.IsActive = f.IsActive
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveAccount]()
	if err != nil {
		return web.Fail(err)
	}

	organization, err := actions.FindOrganization(r, models.LLC)
	if err != nil {
		return web.Fail(err)
	}

	var account models.Account
	form.fill(&account)

	if err := model.CreateRelated(r, &organization, "accounts", &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Account added")

	return web.RedirectRoute("llc.edit")
}

func Update(r *web.Request) *web.Response {
	account, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveAccount]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&account)

	if err := model.Save(r, &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Account saved")

	return web.RedirectRoute("llc.edit")
}

func Destroy(r *web.Request) *web.Response {
	account, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.Transaction]().
		WhereEq("account_id", account.ID).OrWhereEq("to_account_id", account.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if used {
		return web.Invalid("account", "Its transactions would be gone from the books. Turn it off instead.")
	}

	if err := model.Delete(r, &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Account deleted")

	return web.RedirectRoute("llc.edit")
}

func find(r *web.Request) (models.Account, error) {
	return model.Related[models.Account](models.CurrentUser(r), "accounts").FromRoute(r, "account")
}
