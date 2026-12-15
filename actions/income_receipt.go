package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// IncomeReceipt is what the bank credited for income that a client paid in euros.
type IncomeReceipt struct {
	ReceivedOn date.Date `json:"received_on"`
	// Amount is in cents of a dirham.
	Amount int64 `json:"amount"`
}

func (d *IncomeReceipt) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(d,
		rule.Field(&d.ReceivedOn, PastDay(r, "This day hasn't come yet.")...).Label("date"),
		rule.Field(&d.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
	), nil
}

// RecordReceipt gives income in euros the dirhams that arrived, and moves it to the day that they did, which is what
// the self-employed tax counts. It can be done again to correct either, as long as the quarters that it leaves and
// joins aren't declared.
func RecordReceipt(ctx context.Context, income *models.Income, receipt IncomeReceipt) error {
	if !income.IsForeign() {
		return &web.InputError{Fields: validation.Errors{{Field: "amount", Messages: []string{"This income is in dirhams already."}}}}
	}

	days := []date.Date{receipt.ReceivedOn}
	if !income.IsPending() {
		days = append(days, income.ReceivedOn)
	}

	if err := RejectDeclaredQuarter(ctx, income.OrganizationID, "received_on", days...); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		income.Amount = receipt.Amount
		income.ReceivedOn = receipt.ReceivedOn
		income.ConvertedOn = &receipt.ReceivedOn

		return model.Save(ctx, income)
	})
}
