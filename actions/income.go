package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// IncomeDetails are what the user writes about income that has no invoice.
type IncomeDetails struct {
	ClientID   *int64    `json:"client_id"`
	ClientName *string   `json:"client_name"`
	ReceivedOn date.Date `json:"received_on"`
	// Amount is in cents.
	Amount int64   `json:"amount"`
	Note   *string `json:"note"`
}

func (d *IncomeDetails) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(d,
		rule.Field(&d.ClientID, model.Exists[models.Client]().Where("user_id", models.CurrentUser(r).ID)).Label("client"),
		rule.Field(&d.ClientName, rule.When(d.ClientID == nil, rule.Required), rule.Max(255)).Label("client"),
		rule.Field(&d.ReceivedOn, PastDay(r, "This day hasn't come yet.")...).Label("date"),
		rule.Field(&d.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
		rule.Field(&d.Note, rule.Max(255)),
	), nil
}

// UpdateBareIncome changes income that has no invoice, without making one for it.
func UpdateBareIncome(ctx context.Context, income *models.Income, details IncomeDetails) error {
	if err := RejectDeclaredQuarter(ctx, income.OrganizationID, "received_on", income.ReceivedOn, details.ReceivedOn); err != nil {
		return err
	}

	income.ClientID = details.ClientID
	income.ClientName = details.ClientName
	if details.ClientID != nil {
		income.ClientName = nil
	}

	income.ReceivedOn = details.ReceivedOn
	income.Amount = details.Amount
	income.Note = details.Note
	if details.Note != nil && strings.TrimSpace(*details.Note) == "" {
		income.Note = nil
	}

	return model.Save(ctx, income)
}
