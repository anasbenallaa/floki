package seeders

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const consoleLoansFile = "loans.json"

// consoleLoans is the export of the Credits & Debts page. Lent is money that was given, borrowed is money that is owed.
type consoleLoans struct {
	Meta struct {
		Currency string `json:"currency"`
	} `json:"meta"`
	Lent     []consoleLoan `json:"lent"`
	Borrowed []consoleLoan `json:"borrowed"`
}

// consoleLoan is one credit or debt. A credit has borrower_name and issued_date, a debt has lender_name and borrowed_date.
type consoleLoan struct {
	BorrowerName string    `json:"borrower_name"`
	LenderName   string    `json:"lender_name"`
	Amount       Cents     `json:"amount"`
	Currency     string    `json:"currency"`
	IssuedDate   date.Date `json:"issued_date"`
	BorrowedDate date.Date `json:"borrowed_date"`
	DueMonth     int       `json:"due_month"`
	DueYear      int       `json:"due_year"`
	Notes        *string   `json:"notes"`
	Repayments   []consoleRepayment
}

type consoleRepayment struct {
	Amount Cents     `json:"amount"`
	Date   date.Date `json:"date"`
	Notes  *string   `json:"notes"`
}

// consoleLoansSeeder adds the credits and the debts of the export, with every repayment. A loan that is already there,
// by its type, name, date and amount, is left alone, and a repayment that is already there, by its date and amount, is
// too. There is no model for the people: their names are kept on the loans.
func consoleLoansSeeder(ctx context.Context) error {
	if _, err := seededUser(ctx); err != nil {
		return err
	}

	var data consoleLoans
	if found, err := readConsole(ctx, consoleLoansFile, &data); err != nil || !found {
		return err
	}

	if data.Meta.Currency != "" && data.Meta.Currency != "MAD" {
		return fmt.Errorf("the loans are in %q, but the self-employed ones are in MAD", data.Meta.Currency)
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, item := range data.Lent {
			if err := saveConsoleLoan(ctx, &organization, models.Lent, item); err != nil {
				return err
			}
		}

		for _, item := range data.Borrowed {
			if err := saveConsoleLoan(ctx, &organization, models.Borrowed, item); err != nil {
				return err
			}
		}

		return nil
	})
}

func saveConsoleLoan(ctx context.Context, organization *models.Organization, typ models.LoanType, item consoleLoan) error {
	name, on, err := item.counterparty(typ)
	if err != nil {
		return err
	}

	if item.Currency != "" && item.Currency != "MAD" {
		return fmt.Errorf("loan of %s is in %q, but the self-employed ones are in MAD", name, item.Currency)
	}

	due, err := lastOfMonth(item.DueYear, item.DueMonth)
	if err != nil {
		return fmt.Errorf("loan of %s: %w", name, err)
	}

	loan, err := model.Related[models.Loan](organization, "loans").
		WhereEq("type", typ).WhereEq("name", name).WhereEq("date", on).WhereEq("amount", int64(item.Amount)).
		First(ctx)
	if db.IsNotFound(err) {
		loan = models.Loan{
			Type:   typ,
			Name:   name,
			Amount: int64(item.Amount),
			Date:   on,
			DueOn:  &due,
			Note:   blank(item.Notes),
		}
		if err := model.CreateRelated(ctx, organization, "loans", &loan); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	for _, payment := range item.Repayments {
		if err := saveConsoleRepayment(ctx, &loan, payment); err != nil {
			return err
		}
	}

	return nil
}

func saveConsoleRepayment(ctx context.Context, loan *models.Loan, payment consoleRepayment) error {
	if payment.Date.IsZero() {
		return fmt.Errorf("a repayment of %s has no date", loan.Name)
	}
	if payment.Amount <= 0 {
		return fmt.Errorf("a repayment of %s isn't an amount", loan.Name)
	}

	_, _, err := model.FirstOrCreate[models.LoanPayment](ctx,
		db.Values{"loan_id": loan.ID, "date": payment.Date, "amount": int64(payment.Amount)},
		db.Values{"note": blank(payment.Notes)})

	return err
}

func (item consoleLoan) counterparty(typ models.LoanType) (name string, on date.Date, err error) {
	switch typ {
	case models.Lent:
		name, on = item.BorrowerName, item.IssuedDate
	case models.Borrowed:
		name, on = item.LenderName, item.BorrowedDate
	default:
		return "", date.Date{}, fmt.Errorf("loan type %q isn't one", typ)
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return "", date.Date{}, fmt.Errorf("a %s loan has no name", typ.Label())
	}
	if on.IsZero() {
		return "", date.Date{}, fmt.Errorf("the loan of %s has no date", name)
	}
	if item.Amount <= 0 {
		return "", date.Date{}, fmt.Errorf("the loan of %s isn't an amount", name)
	}

	return name, on, nil
}

// lastOfMonth is the last day of a month, which is how a due month of the export is stored on a loan.
func lastOfMonth(year, month int) (date.Date, error) {
	if month < 1 || month > 12 || year < 1 {
		return date.Date{}, fmt.Errorf("%d/%d isn't a month", month, year)
	}

	return date.Date{Year: year, Month: time.Month(month), Day: 1}.AddMonths(1).AddDays(-1), nil
}
