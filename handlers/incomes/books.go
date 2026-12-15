package incomes

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// books has the self-employed income of a year, with what it costs.
type books struct {
	// Quarter is the one to show first.
	Quarter  int              `json:"quarter"`
	Quarters []models.Quarter `json:"quarters"`
	Entries  []entry          `json:"entries"`
	// Before has the last year to compare this one with, if it had any income.
	Before *yearBefore `json:"before"`
	// Clients are the saved ones, to choose from.
	Clients      []bookClient `json:"clients"`
	RevenueLimit int64        `json:"revenueLimit"`
	ClientLimit  int64        `json:"clientLimit"`
	// ClientsAboveLimit may withhold a tax, which the quarters don't have.
	ClientsAboveLimit []string `json:"clientsAboveLimit"`
	// Waiting is the income in euros that the bank didn't credit yet, of any year. None of it is in the quarters.
	Waiting []entry `json:"waiting"`
}

type yearBefore struct {
	// Months have the revenue.
	Months   [12]int64        `json:"months"`
	Quarters []models.Quarter `json:"quarters"`
	// SoFar has the quarters without what came in later than on the same day as today.
	SoFar []models.Quarter `json:"soFar"`
}

type entry struct {
	models.Income
	Name    string          `json:"name"`
	Tax     int64           `json:"tax"`
	Invoice *models.Invoice `json:"invoice"`
	Pending bool            `json:"pending"`
	// Rate is the dirhams for one euro, for income in euros that the bank credited.
	Rate *float64 `json:"rate"`
}

func entryOf(income models.Income) entry {
	return entry{
		Income:  income,
		Name:    income.Name(),
		Tax:     models.TaxOn(income.Amount),
		Invoice: income.Invoice,
		Pending: income.IsPending(),
		Rate:    income.Rate(),
	}
}

type client struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// bookClient also has the country, as clients in France are paid in euros.
type bookClient struct {
	client
	Country string `json:"country"`
}

func readBooks(r *web.Request, year int) (b books, err error) {
	organization, err := actions.FindOrganization(r, models.SelfEmployed)
	if err != nil {
		return b, err
	}

	incomes, err := incomesOf(r, &organization, year)
	if err != nil {
		return b, err
	}

	before, err := incomesOf(r, &organization, year-1)
	if err != nil {
		return b, err
	}

	declarations, err := model.Related[models.Declaration](&organization, "declarations").WhereEq("year", year).Get(r)
	if err != nil {
		return b, err
	}

	b.Clients, err = model.Related[models.Client](models.CurrentUser(r), "clients").
		OrderByRaw("lower(name)").OrderBy("id").
		Select("id", "name", "country").
		Get[bookClient](r)
	if err != nil {
		return b, err
	}

	filters := Filters{Quarter: 4}
	if today := date.Today(r); year == today.Year {
		filters.Quarter = models.QuarterOf(today)
	}
	if err := r.QueryInto(&filters); err != nil {
		return b, err
	}

	b.Quarter = filters.Quarter
	b.Quarters = quartersOf(year, incomes, declarations)
	b.Before = compareWith(year-1, before, date.Today(r).AddYears(-1))
	b.RevenueLimit = models.RevenueLimit
	b.ClientLimit = models.ClientLimit
	b.ClientsAboveLimit = clientsAboveLimit(incomes)
	b.Entries = make([]entry, len(incomes))
	for i, income := range incomes {
		b.Entries[i] = entryOf(income)
	}

	waiting, err := model.Related[models.Income](&organization, "incomes").
		With("client", "invoice").
		WhereNotNull("foreign_amount").WhereNull("converted_on").
		OrderBy("received_on").OrderBy("id").
		Get(r)
	if err != nil {
		return b, err
	}

	b.Waiting = make([]entry, len(waiting))
	for i, income := range waiting {
		b.Waiting[i] = entryOf(income)
	}

	return b, nil
}

func incomesOf(ctx context.Context, organization *models.Organization, year int) ([]models.Income, error) {
	return model.Related[models.Income](organization, "incomes").
		With("client", "invoice").
		WhereBetween("received_on", date.Date{Year: year, Month: 1, Day: 1}, date.Date{Year: year, Month: 12, Day: 31}).
		OrderBy("received_on").OrderBy("id").
		Get(ctx)
}

func compareWith(year int, incomes []models.Income, sameDay date.Date) *yearBefore {
	if len(incomes) == 0 {
		return nil
	}

	before := yearBefore{Quarters: quartersOf(year, incomes, nil)}
	for _, income := range incomes {
		before.Months[income.ReceivedOn.Month-1] += income.Amount
	}

	soFar := slices.DeleteFunc(incomes, func(income models.Income) bool { return income.ReceivedOn.After(sameDay) })
	before.SoFar = quartersOf(year, soFar, nil)

	return &before
}

func quartersOf(year int, incomes []models.Income, declarations []models.Declaration) []models.Quarter {
	var revenues [4]int64
	for _, income := range incomes {
		revenues[models.QuarterOf(income.ReceivedOn)-1] += income.Amount
	}

	quarters := make([]models.Quarter, len(revenues))
	for i, revenue := range revenues {
		quarters[i] = models.NewQuarter(year, i+1, revenue)
	}
	for _, declaration := range declarations {
		quarters[declaration.Quarter-1].Declaration = &declaration
	}

	return quarters
}

// clientsAboveLimit leaves out clients that are known to be abroad, as they don't withhold taxes for Morocco.
func clientsAboveLimit(incomes []models.Income) []string {
	names := []string{}
	paid := map[string]int64{}

	for _, income := range incomes {
		if income.Client != nil && income.Client.Country != "MA" {
			continue
		}

		name := income.Name()
		if paid[name] <= models.ClientLimit && paid[name]+income.Amount > models.ClientLimit {
			names = append(names, name)
		}
		paid[name] += income.Amount
	}

	return names
}
