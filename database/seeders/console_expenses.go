package seeders

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// consoleExpenses is the export with the monthly grid of expenses, which has an amount for each category and month.
// Its categories that are income belong to the income export.
type consoleExpenses struct {
	Summary struct {
		Currency string `json:"assumed_currency"`
	} `json:"summary"`
	Categories []consoleCategory `json:"categories"`
	Entries    []struct {
		ID         int64 `json:"id"`
		Year       int   `json:"year"`
		Month      int   `json:"month"`
		Amount     Cents `json:"amount"`
		CategoryID int64 `json:"category_id"`
	} `json:"entries"`
}

type consoleCategory struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	IsIncome  bool   `json:"is_income"`
	IsFixed   bool   `json:"is_fixed"`
	SortOrder int    `json:"sort_order"`
}

// consoleExpenseLines are the lines of the sheets of each year, which are in the same order as the categories.
func consoleExpenseLines(data consoleExpenses) (map[int][]models.ExpenseLine, error) {
	if data.Summary.Currency != "MAD" {
		return nil, fmt.Errorf("the expenses are in %q, but the self-employed ones are in MAD", data.Summary.Currency)
	}

	categories := slices.DeleteFunc(slices.Clone(data.Categories), func(c consoleCategory) bool {
		return c.IsIncome
	})
	slices.SortStableFunc(categories, func(a, b consoleCategory) int {
		return cmp.Or(cmp.Compare(a.SortOrder, b.SortOrder), cmp.Compare(a.ID, b.ID))
	})

	years := map[int]map[int64]*models.ExpenseLine{}
	lines := map[int][]models.ExpenseLine{}

	for _, entry := range data.Entries {
		if entry.Month < 1 || entry.Month > 12 {
			return nil, fmt.Errorf("expense %d has the month %d", entry.ID, entry.Month)
		}

		if years[entry.Year] == nil {
			years[entry.Year] = map[int64]*models.ExpenseLine{}
		}
		byCategory := years[entry.Year]

		if _, ok := byCategory[entry.CategoryID]; !ok {
			i := slices.IndexFunc(categories, func(c consoleCategory) bool {
				return c.ID == entry.CategoryID
			})
			if i < 0 {
				continue
			}

			kind := models.VariableExpense
			if categories[i].IsFixed {
				kind = models.FixedExpense
			}

			byCategory[entry.CategoryID] = &models.ExpenseLine{
				ID:      "console-" + strconv.FormatInt(entry.CategoryID, 10),
				Type:    kind,
				Name:    strings.TrimSpace(categories[i].Name),
				Amounts: make([]int64, 12),
			}
		}

		byCategory[entry.CategoryID].Amounts[entry.Month-1] += int64(entry.Amount)
	}

	for year, byCategory := range years {
		for _, category := range categories {
			if line, ok := byCategory[category.ID]; ok {
				lines[year] = append(lines[year], *line)
			}
		}
	}

	return lines, nil
}

// consoleExpensesSeeder fills the self-employed expenses of each year with a line for each category, with the amount
// of each month. A line that's there already, by its name, is left alone, as are the others.
func consoleExpensesSeeder(ctx context.Context) error {
	if _, err := seededUser(ctx); err != nil {
		return err
	}

	var data consoleExpenses
	if found, err := readConsole(ctx, consoleExpensesFile, &data); err != nil || !found {
		return err
	}

	organization, err := selfEmployed(ctx)
	if err != nil {
		return err
	}

	lines, err := consoleExpenseLines(data)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		return addExpenseLines(ctx, &organization, lines)
	})
}

// addExpenseLines adds the lines that the sheets don't have yet, by name.
func addExpenseLines(ctx context.Context, organization *models.Organization, years map[int][]models.ExpenseLine) error {
	for year, lines := range years {
		sheet, _, err := model.FirstOrCreate[models.ExpenseSheet](ctx,
			db.Values{"organization_id": organization.ID, "year": year},
			db.Values{"lines": db.NewJSON([]models.ExpenseLine{})})
		if err != nil {
			return err
		}

		changed := false

		for _, line := range lines {
			if slices.ContainsFunc(sheet.Lines.V, func(l models.ExpenseLine) bool { return sameName(l.Name, line.Name) }) {
				continue
			}

			sheet.Lines.V = append(sheet.Lines.V, line)
			changed = true
		}

		if changed {
			if err := model.Save(ctx, &sheet); err != nil {
				return err
			}
		}
	}

	return nil
}

func sameName(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}
