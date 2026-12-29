package mcpservers

import (
	"fmt"
	"maps"
	"math"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/model"

	"app/actions"
	"app/handlers/loans"
	"app/models"
	"app/services"
)

// kwh turns an amount typed in kWh into the Wh that the electricity records keep.
func wh(kwh float64) int64 { return int64(math.Round(kwh * 1000)) }

func kwh(value int64) float64 { return float64(value) / 1000 }

type electricityInput struct {
	Year           int      `json:"year"`
	Month          int      `json:"month"`
	Index          float64  `json:"index"`
	Household      *float64 `json:"household"`
	HouseholdBill  *float64 `json:"household_bill"`
	ReadOn         string   `json:"read_on"`
	PreviousReadOn string   `json:"previous_read_on"`
	Notes          *string  `json:"notes"`
	Lock           bool     `json:"lock"`
}

func electricityReading(r *mcp.Request) (electricityInput, actions.ElectricityReading, string, error) {
	input, err := r.Bind[electricityInput]()
	if err != nil {
		return input, actions.ElectricityReading{}, "", err
	}

	data := map[string]any{"year": input.Year, "month": input.Month, "current_index": wh(input.Index),
		"read_on": input.ReadOn, "household_mode": models.HouseholdFromKWh}
	if input.Household != nil {
		data["household"] = wh(*input.Household)
	}
	if input.HouseholdBill != nil {
		bill, exact := cents(*input.HouseholdBill)
		if !exact {
			return input, actions.ElectricityReading{}, "household_bill can't have more than two decimals.", nil
		}
		data["household_mode"] = models.HouseholdFromBill
		data["household_bill"] = bill
	}
	if input.PreviousReadOn != "" {
		data["previous_read_on"] = input.PreviousReadOn
	}
	if input.Notes != nil {
		data["notes"] = *input.Notes
	}

	var reading actions.ElectricityReading
	problem, err := validateData(r, data, &reading)

	return input, reading, problem, err
}

// validateData binds data into target and checks its own rules.
func validateData(r *mcp.Request, data map[string]any, target any) (string, error) {
	return validateBound(r, data, target)
}

type AddElectricityRecord struct{}

func (AddElectricityRecord) Description() string {
	return "Adds an electricity record for a month, as the electricity form does: the meter index and the household's " +
		"consumption, in kWh, and the reading date. Months are recorded in order, and the month before must be " +
		"confirmed. Set lock to confirm and lock the month once it's saved." + confirmHelp
}

func (AddElectricityRecord) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"year":             property("integer", "The year of the month."),
		"month":            property("integer", "The month, from 1 to 12."),
		"index":            property("number", "The meter index, in kWh."),
		"household":        property("number", "The household's consumption, in kWh."),
		"household_bill":   property("number", "Instead of household: the total of the household's bill, in dirhams."),
		"read_on":          text("The reading date, as YYYY-MM-DD."),
		"previous_read_on": text("Only for the first month: the reading date before it, as YYYY-MM-DD."),
		"notes":            text("Notes, up to 2000 characters."),
		"lock":             property("boolean", "Confirm and lock the month once it's saved."),
	}, "year", "month", "index", "read_on"))
}

func (AddElectricityRecord) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, AddElectricityRecord{})
}

func calculated(r *mcp.Request) (electricityInput, models.ElectricityStatement, string, error) {
	input, reading, problem, err := electricityReading(r)
	if err != nil || problem != "" {
		return input, models.ElectricityStatement{}, problem, err
	}
	var statement models.ElectricityStatement
	if err := actions.CalculateElectricity(r, &statement, reading); err != nil {
		problem, err := invalid(err, "Nothing was saved.")
		return input, statement, problem, err
	}

	return input, statement, "", nil
}

func (AddElectricityRecord) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	input, statement, problem, err := calculated(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	lines := []Line{line("Action", "Add an electricity record"),
		line("Month", fmt.Sprintf("%s %d", monthNames[statement.Month-1], statement.Year)),
		line("Index", fmt.Sprintf("%g → %g kWh", kwh(statement.PreviousIndex), kwh(statement.CurrentIndex))),
		line("Reading date", statement.ReadOn.String()),
		line("Total", amountText(statement.Total)+" MAD")}
	if input.Lock {
		lines = append(lines, line("Lock", "The month is confirmed and locked"))
	}

	return lines, maps.Clone(r.Arguments()), "", nil
}

func (AddElectricityRecord) Apply(r *mcp.Request) (map[string]any, string, error) {
	input, statement, problem, err := calculated(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}
	if input.Lock {
		actions.ConfirmElectricity(r, &statement)
	}
	if err := actions.AssignElectricityReference(r, &statement); err != nil {
		return nil, "", err
	}
	if err := model.CreateRelated(r, models.CurrentUser(r), &statement, "electricity_statements"); err != nil {
		return nil, "", err
	}

	return map[string]any{"added": describeElectricity(statement)}, "", nil
}

func describeElectricity(s models.ElectricityStatement) map[string]any {
	return map[string]any{"id": s.ID, "reference": s.Reference, "year": s.Year, "month": s.Month,
		"previous_index_kwh": kwh(s.PreviousIndex), "index_kwh": kwh(s.CurrentIndex), "household_kwh": kwh(s.Household),
		"read_on": s.ReadOn, "total": money(s.Total), "currency": "MAD", "status": s.Status, "notes": s.Notes}
}

type ListElectricityRecords struct{ readOnly }

func (ListElectricityRecords) Description() string {
	return "Lists the electricity records, newest first, optionally of one year."
}

func (ListElectricityRecords) Schema() mcp.Schema {
	return object(map[string]any{"year": property("integer", "Only this year.")})
}

func (ListElectricityRecords) Handle(r *mcp.Request) (*mcp.Response, error) {
	query := model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
		OrderByDesc("year").OrderByDesc("month")
	if year, ok := r.Arguments()["year"].(float64); ok && year != 0 {
		query = query.WhereEq("year", int(year))
	}
	found, err := query.Get(r)
	if err != nil {
		return nil, err
	}
	list := []map[string]any{}
	for _, s := range found {
		list = append(list, describeElectricity(s))
	}

	return mcp.Structured(map[string]any{"records": list}), nil
}

type GetElectricityRecord struct{ readOnly }

func (GetElectricityRecord) Description() string {
	return "Gets one electricity record with its calculation, by id or by year and month."
}

func (GetElectricityRecord) Schema() mcp.Schema {
	return object(map[string]any{
		"id":    property("integer", "The record."),
		"year":  property("integer", "With month, when the id isn't known."),
		"month": property("integer", "From 1 to 12."),
	})
}

func (GetElectricityRecord) Handle(r *mcp.Request) (*mcp.Response, error) {
	query := model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements")
	arguments := r.Arguments()
	if id, ok := arguments["id"].(float64); ok {
		query = query.WhereEq("id", int64(id))
	} else if year, ok := arguments["year"].(float64); ok {
		month, _ := arguments["month"].(float64)
		query = query.WhereEq("year", int(year)).WhereEq("month", int(month))
	} else {
		return mcp.Error("Give the id, or the year and month."), nil
	}
	found, err := query.Limit(1).Get(r)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return mcp.Error("There's no electricity record for that."), nil
	}
	described := describeElectricity(found[0])
	described["calculation"] = found[0].Calculation.V

	return mcp.Structured(described), nil
}

type GetUptime struct{ readOnly }

func (GetUptime) Description() string {
	return "Checks the servers and monitors: their status, response time and uptime over the day, month and year."
}

func (GetUptime) Schema() mcp.Schema {
	return object(map[string]any{"search": text("Only monitors whose name or address has these words.")})
}

func (GetUptime) Handle(r *mcp.Request) (*mcp.Response, error) {
	client := services.From(r).UptimeKuma
	if !client.IsConnected() {
		return mcp.Structured(map[string]any{"connected": false, "problem": "Uptime Kuma isn't connected in Floki."}), nil
	}
	monitors, err := client.Monitors(r)
	if err != nil {
		return mcp.Structured(map[string]any{"connected": true, "problem": "The monitors couldn't be read from Uptime Kuma."}), nil
	}

	search := lower(r.String("search"))
	list := []map[string]any{}
	for _, m := range monitors {
		if search != "" && !contains(lower(m.Name), search) && !contains(lower(m.Address), search) {
			continue
		}
		percent := func(v *float64) any {
			if v == nil {
				return nil
			}
			return math.Round(*v*10000) / 100
		}
		list = append(list, map[string]any{"id": m.ID, "name": m.Name, "type": m.Type, "address": m.Address,
			"status": m.Status, "response_time_ms": m.ResponseTime, "day_uptime_percent": percent(m.DayUptime),
			"month_uptime_percent": percent(m.MonthUptime), "year_uptime_percent": percent(m.YearUptime)})
	}

	return mcp.Structured(map[string]any{"connected": true, "monitors": list}), nil
}

type loanInput struct {
	Type   models.LoanType `json:"type"`
	Name   string          `json:"name"`
	Amount float64         `json:"amount"`
	Date   string          `json:"date"`
	DueOn  string          `json:"due_on"`
	Note   *string         `json:"note"`
}

func loanForm(r *mcp.Request) (*loans.SaveLoan, string, error) {
	input, err := r.Bind[loanInput]()
	if err != nil {
		return nil, "", err
	}
	amount, exact := cents(input.Amount)
	if !exact {
		return nil, "amount can't have more than two decimals. Nothing was saved.", nil
	}
	data := map[string]any{"type": input.Type, "name": input.Name, "amount": amount, "date": input.Date}
	if input.DueOn != "" {
		data["due_on"] = input.DueOn
	}
	if input.Note != nil {
		data["note"] = *input.Note
	}
	var form loans.SaveLoan
	problem, err := validateBound(r, data, &form)

	return &form, problem, err
}

type AddLoan struct{}

func (AddLoan) Description() string {
	return "Adds a loan: money lent to someone, or a debt borrowed from someone, as the loans page does." + confirmHelp
}

func (AddLoan) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"type":   text("lent or borrowed.", "lent", "borrowed"),
		"name":   text("Who the money was lent to, or borrowed from."),
		"amount": property("number", "The amount, above zero."),
		"date":   text("The day, as YYYY-MM-DD."),
		"due_on": text("When it's due, as YYYY-MM-DD."),
		"note":   text("A note, up to 255 characters."),
	}, "type", "name", "amount", "date"))
}

func (AddLoan) Handle(r *mcp.Request) (*mcp.Response, error) { return gate(r, AddLoan{}) }

func (AddLoan) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	form, problem, err := loanForm(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}
	lines := []Line{line("Action", "Add a loan"), line("Type", form.Type.Label()), line("Name", form.Name),
		line("Amount", amountText(form.Amount)), line("Date", form.Date.String())}
	if form.DueOn != nil {
		lines = append(lines, line("Due", form.DueOn.String()))
	}

	return lines, maps.Clone(r.Arguments()), "", nil
}

func (AddLoan) Apply(r *mcp.Request) (map[string]any, string, error) {
	form, problem, err := loanForm(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}
	org, err := organizationForWrite(r, models.SelfEmployed)
	if err != nil {
		return nil, "", err
	}
	loan := models.Loan{Type: form.Type, Name: form.Name, Amount: form.Amount, Date: form.Date, DueOn: form.DueOn, Note: form.Note}
	if err := model.CreateRelated(r, &org, &loan, "loans"); err != nil {
		return nil, "", err
	}

	return map[string]any{"added": describeLoan(loan)}, "", nil
}

func describeLoan(l models.Loan) map[string]any {
	paid := l.Paid()

	return map[string]any{"id": l.ID, "type": l.Type, "name": l.Name, "amount": money(l.Amount), "paid": money(paid),
		"left": money(l.Amount - paid), "date": l.Date, "due_on": l.DueOn, "note": l.Note}
}

type ListLoans struct{ readOnly }

func (ListLoans) Description() string {
	return "Lists the loans and debts, with what was paid back and what's left."
}

func (ListLoans) Schema() mcp.Schema {
	return object(map[string]any{"type": text("lent or borrowed. Both without it.", "lent", "borrowed")})
}

func (ListLoans) Handle(r *mcp.Request) (*mcp.Response, error) {
	query := model.Related[models.Loan](models.CurrentUser(r), "loans").With("payments").OrderByDesc("date").OrderByDesc("id")
	if kind := r.String("type"); kind != "" {
		query = query.WhereEq("type", kind)
	}
	found, err := query.Get(r)
	if err != nil {
		return nil, err
	}
	list := []map[string]any{}
	for _, l := range found {
		list = append(list, describeLoan(l))
	}

	return mcp.Structured(map[string]any{"loans": list}), nil
}
