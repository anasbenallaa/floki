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

// InvoiceDetails are what the user writes on an invoice. Once it's paid, its income has the same client, day and total.
type InvoiceDetails struct {
	ClientID   *int64               `json:"client_id"`
	ClientName *string              `json:"client_name"`
	IssuedOn   date.Date            `json:"issued_on"`
	Lines      []models.InvoiceLine `json:"lines"`
}

func (d *InvoiceDetails) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(d,
		rule.Field(&d.ClientID, model.Exists[models.Client]().Where("user_id", models.CurrentUser(r).ID)).Label("client"),
		rule.Field(&d.ClientName, rule.When(d.ClientID == nil, rule.Required), rule.Max(255)).Label("client"),
		rule.Field(&d.IssuedOn, PastDay(r, "This day hasn't come yet.")...).Label("date"),
		rule.Field(&d.Lines,
			rule.Message(rule.Required, "Add a line."),
			rule.Max(50),
			rule.Func(func(ctx context.Context, field validation.Field) error {
				if models.TotalOf(d.Lines) < 1 {
					return field.Fail("Write an amount above zero.")
				}

				return nil
			})),
	), nil
}

// PastDay checks a day that something happened on, which is only in the books from the first year.
func PastDay(ctx context.Context, tooLate string) []validation.Rule {
	return []validation.Rule{
		rule.Required,
		rule.AfterOrEqual(date.Date{Year: models.FirstYear, Month: 1, Day: 1}),
		rule.Message(rule.BeforeOrEqual(LatestDay(ctx)), tooLate),
	}
}

func (d InvoiceDetails) fill(invoice *models.Invoice) {
	invoice.ClientID = d.ClientID
	invoice.ClientName = d.ClientName
	invoice.IssuedOn = d.IssuedOn
	invoice.Lines = db.NewJSON(d.Lines)

	if d.ClientID != nil {
		invoice.ClientName = nil
	}
}

// fillIncome gives income what its invoice says. An invoice in euros gives no dirhams: they count once RecordReceipt says
// what the bank credited, on the day it did, so until then the income follows the invoice's day.
func fillIncome(income *models.Income, invoice models.Invoice) {
	summary := invoice.Summary()

	income.ClientID = invoice.ClientID
	income.ClientName = invoice.ClientName
	income.Note = &summary

	if invoice.CurrencyCode() == models.MAD {
		income.Amount = invoice.Total()
		income.ReceivedOn = invoice.IssuedOn

		return
	}

	total := invoice.Total()
	income.ForeignCurrency = invoice.Currency
	income.ForeignAmount = &total

	if income.ConvertedOn == nil {
		income.Amount = 0
		income.ReceivedOn = invoice.IssuedOn
	}
}

// currencyOf is the one that a client is paid in, which is only set for euros as dirhams are what every invoice
// without a currency is in.
func currencyOf(ctx context.Context, clientID *int64) (*string, error) {
	if clientID == nil {
		return nil, nil
	}

	client, err := model.Query[models.Client]().WhereEq("id", *clientID).First(ctx)
	if err != nil {
		return nil, err
	}

	if currency := client.Currency(); currency != models.MAD {
		return &currency, nil
	}

	return nil, nil
}

// AddProforma saves an invoice that isn't paid yet.
func AddProforma(ctx context.Context, organization *models.Organization, details InvoiceDetails, invoice *models.Invoice) error {
	details.fill(invoice)

	currency, err := currencyOf(ctx, details.ClientID)
	if err != nil {
		return err
	}
	invoice.Currency = currency

	return model.CreateRelated(ctx, organization, "invoices", invoice)
}

// AddIncome saves an invoice that was paid already, with its income. It gets the next number of its year unless it has
// one.
func AddIncome(ctx context.Context, organization *models.Organization, details InvoiceDetails, invoice *models.Invoice) error {
	currency, err := currencyOf(ctx, details.ClientID)
	if err != nil {
		return err
	}

	// Income in euros isn't in the quarter of its invoice until the bank credits it, which is checked then...
	if currency == nil {
		if err := RejectDeclaredQuarter(ctx, organization.ID, "issued_on", details.IssuedOn); err != nil {
			return err
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		details.fill(invoice)
		invoice.OrganizationID = organization.ID
		invoice.Currency = currency

		if invoice.Number == "" {
			number, err := nextInvoiceNumber(ctx, organization.ID, invoice.IssuedOn.Year)
			if err != nil {
				return err
			}

			invoice.Number = number
		}

		if err := addIncomeOf(ctx, invoice); err != nil {
			return err
		}

		return model.Create(ctx, invoice)
	})
}

// ConfirmInvoice makes a proforma into an invoice, as the client paid it. It gets the next number of the year it was
// paid in, and its total is income of that day.
func ConfirmInvoice(ctx context.Context, invoice *models.Invoice, paidOn date.Date) error {
	if invoice.CurrencyCode() == models.MAD {
		if err := RejectDeclaredQuarter(ctx, invoice.OrganizationID, "paid_on", paidOn); err != nil {
			return err
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		number, err := nextInvoiceNumber(ctx, invoice.OrganizationID, paidOn.Year)
		if err != nil {
			return err
		}

		invoice.Number = number
		invoice.IssuedOn = paidOn

		if err := addIncomeOf(ctx, invoice); err != nil {
			return err
		}

		return model.Save(ctx, invoice)
	})
}

func addIncomeOf(ctx context.Context, invoice *models.Invoice) error {
	income := models.Income{OrganizationID: invoice.OrganizationID}
	fillIncome(&income, *invoice)

	if err := model.Create(ctx, &income); err != nil {
		return err
	}

	invoice.IncomeID = &income.ID
	invoice.Income = &income

	return nil
}

// UpdateInvoice changes its income along with it, which needs to be loaded.
func UpdateInvoice(ctx context.Context, invoice *models.Invoice, details InvoiceDetails) error {
	if income := invoice.Income; income != nil && !income.IsPending() {
		// Income in euros counts on the day that the bank credited it, whatever the day of its invoice is...
		days := []date.Date{income.ReceivedOn, details.IssuedOn}
		if income.IsForeign() {
			days = days[:1]
		}

		if err := RejectDeclaredQuarter(ctx, invoice.OrganizationID, "issued_on", days...); err != nil {
			return err
		}
	}

	// A proforma follows its client, but a paid invoice keeps the currency that its income has.
	if invoice.Income == nil {
		currency, err := currencyOf(ctx, details.ClientID)
		if err != nil {
			return err
		}
		invoice.Currency = currency
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		details.fill(invoice)

		if invoice.Income != nil {
			fillIncome(invoice.Income, *invoice)

			if err := model.Save(ctx, invoice.Income); err != nil {
				return err
			}
		}

		return model.Save(ctx, invoice)
	})
}

// UpdateIncome changes the invoice of income, which gets a new number when it moves to another year, as each year
// counts its own. The invoice needs its income to be loaded.
func UpdateIncome(ctx context.Context, invoice *models.Invoice, details InvoiceDetails) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if details.IssuedOn.Year != invoice.IssuedOn.Year {
			number, err := nextInvoiceNumber(ctx, invoice.OrganizationID, details.IssuedOn.Year)
			if err != nil {
				return err
			}

			invoice.Number = number
		}

		return UpdateInvoice(ctx, invoice, details)
	})
}

// InvoiceNumbers are the next ones of every year that there can be income in.
type InvoiceNumbers struct {
	Proforma map[int]string `json:"proforma"`
	Invoice  map[int]string `json:"invoice"`
}

func FindInvoiceNumbers(ctx context.Context, organization *models.Organization) (InvoiceNumbers, error) {
	numbers := InvoiceNumbers{Proforma: map[int]string{}, Invoice: map[int]string{}}

	invoices, err := numberedInvoices(ctx, organization.ID)
	if err != nil {
		return numbers, err
	}

	for year := models.FirstYear; year <= LatestDay(ctx).Year; year++ {
		numbers.Proforma[year] = models.NextInvoiceNumber(invoices, true, year)
		numbers.Invoice[year] = models.NextInvoiceNumber(invoices, false, year)
	}

	return numbers, nil
}

// nextInvoiceNumber needs a transaction, which it holds the organization's row of until it ends. Two invoices that are
// numbered at the same time would otherwise count on from the same one, and the second can't be saved.
func nextInvoiceNumber(ctx context.Context, organizationID int64, year int) (string, error) {
	_, err := model.Query[models.Organization]().WhereEq("id", organizationID).LockForUpdate().First(ctx)
	if err != nil {
		return "", err
	}

	invoices, err := numberedInvoices(ctx, organizationID)

	return models.NextInvoiceNumber(invoices, false, year), err
}

func numberedInvoices(ctx context.Context, organizationID int64) ([]models.Invoice, error) {
	return model.Query[models.Invoice]().
		WhereEq("organization_id", organizationID).
		OrderBy("id").
		Get(ctx)
}
