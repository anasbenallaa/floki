package mcpservers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
	"October", "November", "December"}

type expenseInput struct {
	Organization models.OrganizationType `json:"organization"`
	Year         int                     `json:"year"`
	Month        int                     `json:"month"`
	Name         string                  `json:"name"`
	Type         models.ExpenseLineType  `json:"type"`
	Amount       float64                 `json:"amount"`
}

func expenseOrganization(kind models.OrganizationType) models.OrganizationType {
	if kind == "" {
		return models.SelfEmployed
	}

	return kind
}

// sheetLines returns the lines of a year's expense sheet, or those of the last year before it when it's empty, as the
// expenses page starts a new year.
func sheetLines(ctx context.Context, kind models.OrganizationType, year int) ([]models.ExpenseLine, error) {
	found, ok, err := organization(ctx, kind)
	if err != nil || !ok {
		return nil, err
	}

	sheets, err := model.Related[models.ExpenseSheet](&found, "expense_sheets").
		Where("year", "<=", year).WhereRaw("lines <> '[]'").OrderByDesc("year").Limit(1).Get(ctx)
	if err != nil || len(sheets) == 0 {
		return nil, err
	}
	lines := append([]models.ExpenseLine{}, sheets[0].Lines.V...)
	if sheets[0].Year != year {
		for i := range lines {
			lines[i].Amounts = make([]int64, 12)
			lines[i].Repeats = nil
		}
	}

	return lines, nil
}

func expenseCurrency(kind models.OrganizationType) string {
	if kind == models.LLC {
		return "USD"
	}

	return "MAD"
}

type AddExpense struct{}

func (AddExpense) Description() string {
	return "Adds an expense to the expense sheet of a year, as the expenses page does: an amount in a month, on the " +
		"line with that name, or on a new line. Amounts are in dirhams for self-employed." + confirmHelp
}

func (AddExpense) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"name":         text("The expense, like Internet. An existing line with this name gets the amount."),
		"amount":       property("number", "The amount, above zero, like 300 or 49.90."),
		"month":        property("integer", "The month, from 1 to 12."),
		"year":         property("integer", "This year by default."),
		"type":         text("For a new line: fixed or variable. Variable by default.", "fixed", "variable"),
		"organization": text("self-employed by default.", "self-employed", "llc"),
	}, "name", "amount", "month"))
}

func (AddExpense) Handle(r *mcp.Request) (*mcp.Response, error) { return gate(r, AddExpense{}) }

func readExpense(r *mcp.Request) (expenseInput, int64, string, error) {
	input, err := r.Bind[expenseInput]()
	if err != nil {
		return input, 0, "", err
	}
	input.Organization = expenseOrganization(input.Organization)
	input.Name = strings.TrimSpace(input.Name)
	if input.Year == 0 {
		input.Year = date.Today(r).Year
	}
	if input.Type == "" {
		input.Type = models.VariableExpense
	}

	switch {
	case input.Name == "" || len(input.Name) > 100:
		return input, 0, "name is needed, up to 100 characters. Nothing was saved.", nil
	case input.Month < 1 || input.Month > 12:
		return input, 0, "month must be from 1 to 12. Nothing was saved.", nil
	case input.Year < models.FirstYear || input.Year > date.Today(r).Year+1:
		return input, 0, fmt.Sprintf("year must be from %d to %d. Nothing was saved.", models.FirstYear, date.Today(r).Year+1), nil
	case input.Type != models.FixedExpense && input.Type != models.VariableExpense:
		return input, 0, "type must be fixed or variable. Nothing was saved.", nil
	}
	amount, exact := cents(input.Amount)
	if !exact || amount <= 0 {
		return input, 0, "amount must be above zero, with at most two decimals. Nothing was saved.", nil
	}

	return input, amount, "", nil
}

func (AddExpense) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	input, amount, problem, err := readExpense(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	lines, err := sheetLines(r, input.Organization, input.Year)
	if err != nil {
		return nil, nil, "", err
	}
	currency := expenseCurrency(input.Organization)
	card := []Line{line("Action", "Add an expense"), line("Expense", input.Name),
		line("Month", fmt.Sprintf("%s %d", monthNames[input.Month-1], input.Year)),
		line("Amount", amountText(amount)+" "+currency)}
	for _, existing := range lines {
		if strings.EqualFold(existing.Name, input.Name) && len(existing.Amounts) == 12 {
			before := existing.Amounts[input.Month-1]
			card = append(card, line("Already in that month", amountText(before)+" "+currency),
				line("After", amountText(before+amount)+" "+currency))
		}
	}

	prepared := maps.Clone(r.Arguments())
	prepared["year"] = input.Year

	return card, prepared, "", nil
}

func (AddExpense) Apply(r *mcp.Request) (map[string]any, string, error) {
	input, amount, problem, err := readExpense(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}

	org, err := organizationForWrite(r, input.Organization)
	if err != nil {
		return nil, "", err
	}

	lines, err := sheetLines(r, input.Organization, input.Year)
	if err != nil {
		return nil, "", err
	}
	index := -1
	for i, existing := range lines {
		if strings.EqualFold(existing.Name, input.Name) {
			index = i
		}
	}
	if index < 0 {
		id := make([]byte, 8)
		_, _ = rand.Read(id)
		lines = append(lines, models.ExpenseLine{ID: hex.EncodeToString(id), Type: input.Type, Name: input.Name, Amounts: make([]int64, 12)})
		index = len(lines) - 1
	}
	if len(lines[index].Amounts) != 12 {
		lines[index].Amounts = make([]int64, 12)
	}
	lines[index].Amounts[input.Month-1] += amount

	if _, _, err := model.UpdateOrCreate[models.ExpenseSheet](r,
		db.Values{"organization_id": org.ID, "year": input.Year},
		db.Values{"lines": db.NewJSON(lines)},
	); err != nil {
		return nil, "", err
	}

	return map[string]any{"added": map[string]any{
		"name": lines[index].Name, "month": input.Month, "year": input.Year,
		"amount_in_month": money(lines[index].Amounts[input.Month-1]), "currency": expenseCurrency(input.Organization),
	}}, "", nil
}

func organizationForWrite(ctx context.Context, kind models.OrganizationType) (models.Organization, error) {
	found, ok, err := organization(ctx, kind)
	if err != nil {
		return found, err
	}
	if ok {
		return found, nil
	}
	created, _, err := model.FirstOrCreate[models.Organization](ctx, db.Values{"user_id": models.CurrentUser(ctx).ID, "type": kind}, nil)

	return created, err
}

func expenseLinesFor(r *mcp.Request) (models.OrganizationType, int, []models.ExpenseLine, error) {
	input, err := r.Bind[expenseInput]()
	if err != nil {
		return "", 0, nil, err
	}
	kind := expenseOrganization(input.Organization)
	year := input.Year
	if year == 0 {
		year = date.Today(r).Year
	}
	lines, err := sheetLines(r, kind, year)

	return kind, year, lines, err
}

func describeExpenseLine(l models.ExpenseLine, month int) map[string]any {
	months := make([]float64, len(l.Amounts))
	var total int64
	for i, amount := range l.Amounts {
		months[i] = money(amount)
		total += amount
	}
	described := map[string]any{"id": l.ID, "name": l.Name, "type": l.Type, "months": months, "year_total": money(total)}
	if month >= 1 && month <= 12 && len(l.Amounts) == 12 {
		described["month_amount"] = money(l.Amounts[month-1])
	}

	return described
}

type GetExpense struct{ readOnly }

func (GetExpense) Description() string {
	return "Gets the details of one expense line: its type, and its amount in each month of the year."
}

func (GetExpense) Schema() mcp.Schema {
	return object(map[string]any{
		"name":         text("The expense, or part of its name."),
		"year":         property("integer", "This year by default."),
		"organization": text("self-employed by default.", "self-employed", "llc"),
	}, "name")
}

func (GetExpense) Handle(r *mcp.Request) (*mcp.Response, error) {
	kind, year, lines, err := expenseLinesFor(r)
	if err != nil {
		return nil, err
	}
	name := strings.ToLower(strings.TrimSpace(r.String("name")))
	found := []map[string]any{}
	for _, l := range lines {
		if name != "" && strings.Contains(strings.ToLower(l.Name), name) {
			found = append(found, describeExpenseLine(l, 0))
		}
	}

	return mcp.Structured(map[string]any{"organization": kind, "year": year, "currency": expenseCurrency(kind), "expenses": found}), nil
}

type ExpenseBreakdown struct{ readOnly }

func (ExpenseBreakdown) Description() string {
	return "Breaks down the expenses of a month by type, fixed and variable, with each line and the totals. Without a " +
		"month, it breaks down the whole year."
}

func (ExpenseBreakdown) Schema() mcp.Schema {
	return object(map[string]any{
		"month":        property("integer", "The month, from 1 to 12. The whole year without it."),
		"year":         property("integer", "This year by default."),
		"type":         text("Only fixed or only variable.", "fixed", "variable"),
		"organization": text("self-employed by default.", "self-employed", "llc"),
	})
}

func (ExpenseBreakdown) Handle(r *mcp.Request) (*mcp.Response, error) {
	kind, year, lines, err := expenseLinesFor(r)
	if err != nil {
		return nil, err
	}
	month, _ := r.Arguments()["month"].(float64)
	only := r.String("type")

	groups := map[models.ExpenseLineType][]map[string]any{models.FixedExpense: {}, models.VariableExpense: {}}
	totals := map[models.ExpenseLineType]int64{}
	for _, l := range lines {
		if only != "" && string(l.Type) != only {
			continue
		}
		var amount int64
		if month >= 1 && month <= 12 {
			if len(l.Amounts) == 12 {
				amount = l.Amounts[int(month)-1]
			}
		} else {
			for _, a := range l.Amounts {
				amount += a
			}
		}
		groups[l.Type] = append(groups[l.Type], map[string]any{"name": l.Name, "amount": money(amount)})
		totals[l.Type] += amount
	}

	result := map[string]any{"organization": kind, "year": year, "currency": expenseCurrency(kind),
		"fixed":    map[string]any{"lines": groups[models.FixedExpense], "total": money(totals[models.FixedExpense])},
		"variable": map[string]any{"lines": groups[models.VariableExpense], "total": money(totals[models.VariableExpense])},
		"total":    money(totals[models.FixedExpense] + totals[models.VariableExpense]),
	}
	if month >= 1 && month <= 12 {
		result["month"] = int(month)
	}

	return mcp.Structured(result), nil
}
