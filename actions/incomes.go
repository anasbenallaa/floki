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

// IncomeDetails are what the user writes about income, on its own or on its invoice.
type IncomeDetails struct {
	ClientID   *int64    `json:"client_id"`
	ClientName *string   `json:"client_name"`
	Amount     int64     `json:"amount"`
	ReceivedOn date.Date `json:"received_on"`
	Note       *string   `json:"note"`
}

func (d *IncomeDetails) Rules(r *web.Request) (validation.Rules, error) {
	firstDay := date.Date{Year: models.FirstYear, Month: 1, Day: 1}

	return validation.For(d,
		rule.Field(&d.ClientID, model.Exists[models.Client]().Where("user_id", models.CurrentUser(r).ID)).Label("client"),
		rule.Field(&d.ClientName, rule.When(d.ClientID == nil, rule.Required), rule.Max(255)).Label("client"),
		rule.Field(&d.Amount, rule.Required, rule.Message(rule.Between(1, models.MaxAmount), "Write an amount above zero.")),
		rule.Field(&d.ReceivedOn,
			rule.Required,
			rule.AfterOrEqual(firstDay),
			rule.Message(rule.BeforeOrEqual(LatestDay(r)), "Add the money once you have it.")).Label("date"),
		rule.Field(&d.Note, rule.Max(255)).Label("description"),
	), nil
}

func (d IncomeDetails) fill(income *models.Income) {
	income.ClientID = d.ClientID
	income.ClientName = d.ClientName
	income.Amount = d.Amount
	income.ReceivedOn = d.ReceivedOn
	income.Note = d.Note

	if d.ClientID != nil {
		income.ClientName = nil
	}
}

// AddIncome also saves the invoice for it, which gets the next number unless it has one.
func AddIncome(ctx context.Context, organization *models.Organization, details IncomeDetails, invoice *models.Invoice) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if invoice.Number == "" {
			number, err := nextInvoiceNumber(ctx, organization.ID, details.ReceivedOn.Year)
			if err != nil {
				return err
			}

			invoice.Number = number
		}

		var income models.Income
		details.fill(&income)

		if err := model.CreateRelated(ctx, organization, "incomes", &income); err != nil {
			return err
		}

		invoice.IncomeID = income.ID

		return model.CreateRelated(ctx, organization, "invoices", invoice)
	})
}

// UpdateIncome gives the invoice a new number when the income moves to another year, as each year counts its own.
func UpdateIncome(ctx context.Context, income *models.Income, details IncomeDetails) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if details.ReceivedOn.Year != income.ReceivedOn.Year {
			number, err := nextInvoiceNumber(ctx, income.OrganizationID, details.ReceivedOn.Year)
			if err != nil {
				return err
			}

			_, err = model.Related[models.Invoice](income, "invoice").Update(ctx, db.Values{"number": number})
			if err != nil {
				return err
			}
		}

		details.fill(income)

		return model.Save(ctx, income)
	})
}

// UpdateInvoice changes the income along with it.
func UpdateInvoice(ctx context.Context, invoice *models.Invoice, details IncomeDetails) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		details.fill(invoice.Income)

		if err := model.Save(ctx, invoice.Income); err != nil {
			return err
		}

		return model.Save(ctx, invoice)
	})
}

// FindInvoiceNumbers returns the next number of every year that there can be income in.
func FindInvoiceNumbers(ctx context.Context, organization *models.Organization) (map[int]string, error) {
	invoices, err := numberedInvoices(ctx, organization.ID)
	if err != nil {
		return nil, err
	}

	numbers := map[int]string{}
	for year := models.FirstYear; year <= LatestDay(ctx).Year; year++ {
		numbers[year] = models.NextInvoiceNumber(invoices, year)
	}

	return numbers, nil
}

func nextInvoiceNumber(ctx context.Context, organizationID int64, year int) (string, error) {
	invoices, err := numberedInvoices(ctx, organizationID)

	return models.NextInvoiceNumber(invoices, year), err
}

func numberedInvoices(ctx context.Context, organizationID int64) ([]models.Invoice, error) {
	return model.Query[models.Invoice]().
		WhereEq("organization_id", organizationID).
		With("income").
		OrderBy("id").
		Get(ctx)
}
