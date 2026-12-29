package expenses

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// AddExpense is one new line of a year's sheet. Without Every it's spent once, in Month.
type AddExpense struct {
	Type   models.ExpenseLineType `json:"type"`
	Name   string                 `json:"name"`
	Amount int64                  `json:"amount"`
	// Month is from 1 to 12.
	Month int `json:"month"`
	Every int `json:"every"`
}

func (f *AddExpense) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.ExpenseLineTypes...)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Amount, rule.Required, rule.Between(1, models.MaxPrice)),
		rule.Field(&f.Month, rule.Required, rule.Between(1, 12)),
		rule.Field(&f.Every, rule.Between(0, 12)),
	)
}

func (f AddExpense) line() models.ExpenseLine {
	id := make([]byte, 8)
	_, _ = rand.Read(id)
	line := models.ExpenseLine{ID: hex.EncodeToString(id), Type: f.Type, Name: f.Name, Amounts: make([]int64, 12)}
	line.Amounts[f.Month-1] = f.Amount

	if f.Every > 0 {
		line.Repeats = &models.ExpenseRepetition{Amount: f.Amount, Every: f.Every, From: f.Month - 1}
		for i := f.Month - 1; i < 12; i += f.Every {
			line.Amounts[i] = f.Amount
		}
	}

	return line
}

type mobileSheet struct {
	Organization models.OrganizationType `json:"organization"`
	Year         int                     `json:"year"`
	FirstYear    int                     `json:"first_year"`
	LastYear     int                     `json:"last_year"`
	Currency     string                  `json:"currency"`
	Total        int64                   `json:"total"`
	Months       [12]int64               `json:"months"`
	LockedMonths []int                   `json:"locked_months"`
	Lines        []models.ExpenseLine    `json:"lines"`
}

func MobileShow(r *web.Request) *web.Response {
	organization, year, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	lines, err := linesOf(r, &organization, int(year))
	if err != nil {
		return web.Fail(err)
	}
	sheet, err := sheetOf(r, &organization, int(year), lines)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(sheet)
}

// MobileStore adds a line and leaves the others as they are.
func MobileStore(r *web.Request) *web.Response {
	organization, year, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AddExpense]()
	if err != nil {
		return web.Fail(err)
	}
	line := form.line()

	var sheet mobileSheet
	err = db.Transaction(r, func(ctx context.Context) error {
		// Two lines added at once would otherwise overwrite each other...
		if _, err := model.Query[models.Organization]().WhereEq("id", organization.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		lines, err := linesOf(ctx, &organization, int(year))
		if err != nil {
			return err
		}
		if len(lines) >= 200 {
			return &web.InputError{Fields: validation.Errors{{Field: "name", Messages: []string{"A year holds at most 200 expenses."}}}}
		}

		if sheet, err = sheetOf(ctx, &organization, int(year), append(lines, line)); err != nil {
			return err
		}
		for _, month := range sheet.LockedMonths {
			if line.Amounts[month-1] != 0 {
				return &web.InputError{Fields: validation.Errors{{Field: "month", Messages: []string{
					time.Month(month).String() + " is locked. Choose an open month.",
				}}}}
			}
		}

		_, _, err = model.UpdateOrCreate[models.ExpenseSheet](ctx,
			db.Values{"organization_id": organization.ID, "year": year},
			db.Values{"lines": db.NewJSON(sheet.Lines)},
		)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(sheet)
}

func linesOf(ctx context.Context, organization *models.Organization, year int) ([]models.ExpenseLine, error) {
	sheets, err := model.Related[models.ExpenseSheet](organization, "expense_sheets").WhereEq("year", year).Get(ctx)
	if err != nil || len(sheets) == 0 {
		return []models.ExpenseLine{}, err
	}

	return append([]models.ExpenseLine{}, sheets[0].Lines.V...), nil
}

func sheetOf(ctx context.Context, organization *models.Organization, year int, lines []models.ExpenseLine) (mobileSheet, error) {
	sheet := mobileSheet{
		Organization: organization.Type, Year: year, FirstYear: models.FirstYear, LastYear: lastYear(ctx),
		Currency: models.MAD, LockedMonths: []int{}, Lines: lines,
	}
	for _, line := range lines {
		for i, amount := range line.Amounts {
			if i < 12 {
				sheet.Months[i] += amount
				sheet.Total += amount
			}
		}
	}

	if organization.Type == models.LLC {
		sheet.Currency = "USD"
		locked, err := model.Related[models.LockedMonth](organization, "locked_months").WhereEq("year", year).OrderBy("month").Get(ctx)
		for _, month := range locked {
			sheet.LockedMonths = append(sheet.LockedMonths, month.Month)
		}

		return sheet, err
	}

	for quarter := range 4 {
		day := date.Date{Year: year, Month: time.Month(quarter*3 + 1), Day: 1}
		declared, err := actions.IsDeclaredQuarter(ctx, organization.ID, day)
		if err != nil {
			return sheet, err
		}
		if declared {
			sheet.LockedMonths = append(sheet.LockedMonths, quarter*3+1, quarter*3+2, quarter*3+3)
		}
	}

	return sheet, nil
}
