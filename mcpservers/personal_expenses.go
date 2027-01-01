package mcpservers

import (
	"fmt"
	"maps"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/handlers/personalexpenses"
	"app/models"
)

type listPersonalExpensesInput struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

type ListPersonalExpenses struct{ readOnly }

func (ListPersonalExpenses) Description() string {
	return "Lists daily personal expenses (in MAD) for a month, grouped by day with daily totals and the month total."
}

func (ListPersonalExpenses) Schema() mcp.Schema {
	return object(map[string]any{
		"year":  property("integer", "Year, like 2027. Current year in Africa/Casablanca by default."),
		"month": property("integer", "Month from 1 to 12. Current month in Africa/Casablanca by default."),
	})
}

func (ListPersonalExpenses) Handle(r *mcp.Request) (*mcp.Response, error) {
	input, err := r.Bind[listPersonalExpensesInput]()
	if err != nil {
		return nil, err
	}
	today := personalexpenses.Today(r)
	if input.Year == 0 {
		input.Year = today.Year
	}
	if input.Month == 0 {
		input.Month = int(today.Month)
	}
	if input.Month < 1 || input.Month > 12 {
		return mcp.Text("month must be from 1 to 12."), nil
	}
	if input.Year < models.FirstYear || input.Year > today.Year+1 {
		return mcp.Text(fmt.Sprintf("year must be from %d to %d.", models.FirstYear, today.Year+1)), nil
	}

	summary, err := personalexpenses.BuildMonthSummary(r, models.CurrentUser(r), input.Year, input.Month)
	if err != nil {
		return nil, err
	}

	days := make([]map[string]any, 0, len(summary.Days))
	for _, day := range summary.Days {
		items := make([]map[string]any, 0, len(day.Entries))
		for _, entry := range day.Entries {
			item := map[string]any{
				"id":     entry.ID,
				"label":  entry.Label,
				"amount": amountText(entry.Amount),
			}
			if entry.Note != nil {
				item["note"] = *entry.Note
			}
			items = append(items, item)
		}
		days = append(days, map[string]any{
			"date":    day.Date.String(),
			"total":   amountText(day.Total),
			"entries": items,
		})
	}

	return mcp.JSON(map[string]any{
		"year":     summary.Year,
		"month":    summary.Month,
		"currency": summary.Currency,
		"total":    amountText(summary.Total),
		"count":    summary.Count,
		"days":     days,
	}), nil
}

type addPersonalExpenseInput struct {
	Date   string  `json:"date"`
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
	Note   string  `json:"note"`
}

type AddPersonalExpense struct{}

func (AddPersonalExpense) Description() string {
	return "Adds a daily personal expense in Moroccan dirhams (MAD). Never affects self-employed or LLC books." + confirmHelp
}

func (AddPersonalExpense) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"label":  text("What was spent on, like Taxi, Gheda, or Recharge."),
		"amount": property("number", "Amount in MAD above zero, like 20 or 44.50."),
		"date":   text("Date in YYYY-MM-DD format. Today in Africa/Casablanca by default."),
		"note":   text("Optional short note."),
	}, "label", "amount"))
}

func (AddPersonalExpense) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, AddPersonalExpense{})
}

func readPersonalExpense(r *mcp.Request) (addPersonalExpenseInput, date.Date, int64, *string, string, error) {
	input, err := r.Bind[addPersonalExpenseInput]()
	if err != nil {
		return input, date.Date{}, 0, nil, "", err
	}
	input.Label = strings.TrimSpace(input.Label)
	if input.Label == "" || len(input.Label) > 100 {
		return input, date.Date{}, 0, nil, "label is needed, up to 100 characters. Nothing was saved.", nil
	}

	var parsed date.Date
	if strings.TrimSpace(input.Date) == "" {
		parsed = personalexpenses.Today(r)
	} else {
		parsed, err = date.Parse(strings.TrimSpace(input.Date))
		if err != nil {
			return input, date.Date{}, 0, nil, "date must be in YYYY-MM-DD format. Nothing was saved.", nil
		}
	}

	amount, exact := cents(input.Amount)
	if !exact || amount <= 0 {
		return input, date.Date{}, 0, nil, "amount must be above zero, with at most two decimals. Nothing was saved.", nil
	}

	var note *string
	trimmedNote := strings.TrimSpace(input.Note)
	if len(trimmedNote) > 500 {
		return input, date.Date{}, 0, nil, "note must be at most 500 characters. Nothing was saved.", nil
	}
	if trimmedNote != "" {
		note = &trimmedNote
	}

	return input, parsed, amount, note, "", nil
}

func (AddPersonalExpense) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	input, parsed, amount, note, problem, err := readPersonalExpense(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	card := []Line{
		line("Action", "Add a personal expense"),
		line("Date", parsed.String()),
		line("Label", input.Label),
		line("Amount", amountText(amount)+" MAD"),
	}
	if note != nil {
		card = append(card, line("Note", *note))
	}

	prepared := maps.Clone(r.Arguments())
	prepared["date"] = parsed.String()
	prepared["label"] = input.Label

	return card, prepared, "", nil
}

func (AddPersonalExpense) Apply(r *mcp.Request) (map[string]any, string, error) {
	input, parsed, amount, note, problem, err := readPersonalExpense(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}

	entry := models.PersonalExpense{
		Date:   parsed,
		Label:  input.Label,
		Amount: amount,
		Note:   note,
	}
	if err := model.CreateRelated(r, models.CurrentUser(r), &entry, "personal_expenses"); err != nil {
		return nil, "", err
	}

	return map[string]any{
		"saved":    true,
		"id":       entry.ID,
		"date":     entry.Date.String(),
		"label":    entry.Label,
		"amount":   amountText(entry.Amount),
		"currency": "MAD",
	}, "", nil
}
