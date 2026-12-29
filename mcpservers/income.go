package mcpservers

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http/httptest"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// validateWithRequest checks a form whose rules need the request, as the pages validate it.
func validateWithRequest[T any](ctx context.Context, data map[string]any, target *T, rules func(target *T, r *web.Request) (validation.Rules, error)) (string, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		return "The arguments are invalid.", nil
	}

	// A request of its own, carrying the context, as the rules read the user and the day from it.
	r := (&web.Request{Request: httptest.NewRequest("POST", "/", nil)}).WithContext(ctx)
	fields, err := rules(target, r)
	if err != nil {
		return "", err
	}
	failed, err := validation.Validator{Rules: fields}.Validate(ctx, validation.Input{Target: target, Data: data})
	if err != nil {
		return "", err
	}

	return explainErrors(failed, "Nothing was saved."), nil
}

// selfEmployed finds the self-employed organization without starting one.
func selfEmployed(ctx context.Context) (models.Organization, bool, error) {
	return organization(ctx, models.SelfEmployed)
}

type incomeLine struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Price       float64 `json:"price"`
}

// incomeDetails turns the arguments into the details of the income form, with prices in cents.
func incomeDetails(r *mcp.Request) (map[string]any, *actions.InvoiceDetails, string, error) {
	arguments := r.Arguments()
	data := map[string]any{}
	for _, name := range []string{"client_id", "client_name"} {
		if value, ok := arguments[name]; ok && value != nil && value != "" {
			data[name] = value
		}
	}
	if day, ok := arguments["date"].(string); ok {
		data["issued_on"] = strings.TrimSpace(day)
	}

	lines := []any{}
	if raw, ok := arguments["lines"].([]any); ok {
		for i, item := range raw {
			fields, _ := item.(map[string]any)
			line := map[string]any{"description": fields["description"], "quantity": fields["quantity"]}
			if line["quantity"] == nil {
				line["quantity"] = 1.0
			}
			if price, ok := fields["price"].(float64); ok {
				value, exact := cents(price)
				if !exact {
					return nil, nil, fmt.Sprintf("lines.%d.price can't have more than two decimals.", i), nil
				}
				line["price"] = value
			}
			lines = append(lines, any(line))
		}
	}
	data["lines"] = lines

	var details actions.InvoiceDetails
	problem, err := validateWithRequest(r, data, &details, (*actions.InvoiceDetails).Rules)

	return data, &details, problem, err
}

func incomeLines(r *mcp.Request, details *actions.InvoiceDetails) ([]Line, error) {
	client := "—"
	if details.ClientID != nil {
		found, err := model.Related[models.Client](models.CurrentUser(r), "clients").WhereEq("id", *details.ClientID).Limit(1).Get(r)
		if err != nil {
			return nil, err
		}
		if len(found) > 0 {
			client = found[0].Name
		}
	} else if details.ClientName != nil {
		client = *details.ClientName
	}

	lines := []Line{line("Action", "Add self-employed income"), line("Client", client), line("Date", details.IssuedOn.String())}
	var total int64
	for _, item := range details.Lines {
		total += item.Amount()
		lines = append(lines, line(item.Description, fmt.Sprintf("%g × %s", item.Quantity, amountText(item.Price))))
	}

	return append(lines, line("Total", amountText(total))), nil
}

func amountText(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

type AddSelfEmployedIncome struct{}

func (AddSelfEmployedIncome) Description() string {
	return "Adds income to the self-employed books, with its invoice, as the income form does. Give the client, the " +
		"day it was paid, and the lines. A day in a quarter that's declared already is refused." + confirmHelp
}

func (AddSelfEmployedIncome) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"client_id":   property("integer", "A saved client from list-clients."),
		"client_name": text("The client's name, when it isn't a saved client."),
		"date":        text("The day it was paid, as YYYY-MM-DD."),
		"lines": map[string]any{"type": "array", "description": "What was paid for.", "items": map[string]any{
			"type": "object", "additionalProperties": false,
			"properties": map[string]any{
				"description": text("What the line is for."),
				"quantity":    property("number", "1 by default."),
				"price":       property("number", "The price of one, in the client's currency, like 1500 or 99.50."),
			},
			"required": []string{"description", "price"},
		}},
	}, "date", "lines"))
}

func (AddSelfEmployedIncome) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, AddSelfEmployedIncome{})
}

func (AddSelfEmployedIncome) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	_, details, problem, err := incomeDetails(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}
	if problem, err := declaredRefusal(r, details); err != nil || problem != "" {
		return nil, nil, problem, err
	}

	lines, err := incomeLines(r, details)

	return lines, maps.Clone(r.Arguments()), "", err
}

// declaredRefusal refuses income in a quarter that's declared, as AddIncome does when it saves.
func declaredRefusal(ctx context.Context, details *actions.InvoiceDetails) (string, error) {
	found, ok, err := selfEmployed(ctx)
	if err != nil || !ok {
		return "", err
	}
	declared, err := actions.IsDeclaredQuarter(ctx, found.ID, details.IssuedOn)
	if err != nil || !declared {
		return "", err
	}

	return "That quarter is declared already, so its income can't be changed. Nothing was saved.", nil
}

func (AddSelfEmployedIncome) Apply(r *mcp.Request) (map[string]any, string, error) {
	_, details, problem, err := incomeDetails(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}

	found, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return nil, "", err
	}

	var invoice models.Invoice
	if err := actions.AddIncome(r, &found, *details, &invoice); err != nil {
		problem, err := invalid(err, "Nothing was saved.")
		if problem == "" && err == nil {
			problem = "Nothing was saved."
		}

		return nil, problem, err
	}

	return map[string]any{"added": map[string]any{
		"invoice": invoice.Number, "date": invoice.IssuedOn, "total": money(models.TotalOf(invoice.Lines.V)),
	}}, "", nil
}

func describeIncome(i models.Income) map[string]any {
	described := map[string]any{
		"id": i.ID, "date": i.ReceivedOn, "amount": money(i.Amount), "currency": "MAD", "note": i.Note,
		"client": i.ClientName,
	}
	if i.Client != nil {
		described["client"] = i.Client.Name
	}
	if i.Invoice != nil {
		described["invoice"] = i.Invoice.Number
	}
	if i.IsForeign() {
		described["foreign_amount"] = money(deref(i.ForeignAmount))
		described["foreign_currency"] = deref(i.ForeignCurrency)
		described["credited_on"] = i.ConvertedOn
		described["waiting_for_bank"] = i.IsPending()
	}

	return described
}

func incomesIn(ctx context.Context, year int) ([]models.Income, error) {
	found, ok, err := selfEmployed(ctx)
	if err != nil || !ok {
		return nil, err
	}

	return model.Related[models.Income](&found, "incomes").With("client").With("invoice").
		WhereRaw("extract(year from received_on) = ?", year).
		OrderByDesc("received_on").OrderByDesc("id").
		Get(ctx)
}

type ListIncome struct{ readOnly }

func (ListIncome) Description() string {
	return "Lists the income of the self-employed books for a year, newest first, optionally only one quarter or one client."
}

func (ListIncome) Schema() mcp.Schema {
	return object(map[string]any{
		"year":    property("integer", "This year by default."),
		"quarter": property("integer", "Only this quarter, from 1 to 4."),
		"client":  text("Only income whose client has these words in its name."),
	})
}

func (ListIncome) Handle(r *mcp.Request) (*mcp.Response, error) {
	input, err := r.Bind[struct {
		Year    int    `json:"year"`
		Quarter int    `json:"quarter"`
		Client  string `json:"client"`
	}]()
	if err != nil {
		return nil, err
	}
	if input.Year == 0 {
		input.Year = date.Today(r).Year
	}

	found, err := incomesIn(r, input.Year)
	if err != nil {
		return nil, err
	}

	list := []map[string]any{}
	var total int64
	for _, income := range found {
		described := describeIncome(income)
		if input.Quarter != 0 && models.QuarterOf(income.ReceivedOn) != input.Quarter {
			continue
		}
		if input.Client != "" && !strings.Contains(strings.ToLower(fmt.Sprint(described["client"])), strings.ToLower(input.Client)) {
			continue
		}
		if !income.IsPending() {
			total += income.Amount
		}
		list = append(list, described)
	}

	return mcp.Structured(map[string]any{"year": input.Year, "currency": "MAD", "total": money(total), "income": list}), nil
}

type GetIncome struct{ readOnly }

func (GetIncome) Description() string {
	return "Gets one income of the self-employed books, by its id from list-income."
}

func (GetIncome) Schema() mcp.Schema {
	return object(map[string]any{"id": property("integer", "The income.")}, "id")
}

func (GetIncome) Handle(r *mcp.Request) (*mcp.Response, error) {
	found, ok, err := selfEmployed(r)
	if err != nil {
		return nil, err
	}
	id, _ := r.Arguments()["id"].(float64)
	var incomes []models.Income
	if ok {
		incomes, err = model.Related[models.Income](&found, "incomes").With("client").With("invoice").
			WhereEq("id", int64(id)).Limit(1).Get(r)
		if err != nil {
			return nil, err
		}
	}
	if len(incomes) == 0 {
		return mcp.Error(fmt.Sprintf("There's no income with the id %d.", int64(id))), nil
	}

	return mcp.Structured(describeIncome(incomes[0])), nil
}

type GetSelfEmployed struct{ readOnly }

func (GetSelfEmployed) Description() string {
	return "Gets the self-employed profile and settings: name, profession, address, ICE, IF, CNSS, patente, phone and " +
		"email, with the quarters declared in a year."
}

func (GetSelfEmployed) Schema() mcp.Schema {
	return object(map[string]any{"year": property("integer", "For the declared quarters. This year by default.")})
}

func (GetSelfEmployed) Handle(r *mcp.Request) (*mcp.Response, error) {
	year, _ := r.Arguments()["year"].(float64)
	if year == 0 {
		year = float64(date.Today(r).Year)
	}

	found, ok, err := selfEmployed(r)
	if err != nil {
		return nil, err
	}
	if !ok {
		return mcp.Structured(map[string]any{"profile": nil, "note": "The self-employed profile isn't filled in yet."}), nil
	}

	declared := []map[string]any{}
	declarations, err := model.Related[models.Declaration](&found, "declarations").WhereEq("year", int(year)).OrderBy("quarter").Get(r)
	if err != nil {
		return nil, err
	}
	for _, d := range declarations {
		declared = append(declared, map[string]any{"quarter": d.Quarter, "declared_on": d.DeclaredOn, "revenue": money(d.Revenue)})
	}

	return mcp.Structured(map[string]any{
		"profile": map[string]any{
			"name": found.Name, "profession": found.Profession, "address": found.Address, "city": found.City,
			"zip_code": found.ZipCode, "ice": found.ICE, "fiscal_id": found.FiscalID, "cnss": found.CNSS,
			"patente": found.Patente, "phone": found.Phone, "email": found.Email,
		},
		"year": int(year), "declared_quarters": declared,
	}), nil
}

// validateBound binds data into target and checks the rules of its own Rules method.
func validateBound(ctx context.Context, data map[string]any, target any) (string, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		return "The arguments are invalid.", nil
	}

	failed, err := validation.Validator{}.Validate(ctx, validation.Input{Target: target, Data: data})
	if err != nil {
		return "", err
	}

	return explainErrors(failed, "Nothing was saved."), nil
}

func lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func contains(s, part string) bool { return strings.Contains(s, part) }
