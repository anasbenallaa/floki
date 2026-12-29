package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type mobileFigures struct {
	Organization  models.OrganizationType `json:"organization"`
	Currency      string                  `json:"currency"`
	Revenue       int64                   `json:"revenue"`
	Expenses      int64                   `json:"expenses"`
	Profit        int64                   `json:"profit"`
	ProfitMAD     *int64                  `json:"profit_mad"`
	RevenueMonths months                  `json:"revenue_months"`
	ExpenseMonths months                  `json:"expense_months"`
}

func figuresOf(kind models.OrganizationType, currency string, month int, revenue, spent months) mobileFigures {
	f := mobileFigures{
		Organization: kind, Currency: currency, Revenue: revenue.until(month), Expenses: spent.until(month),
		RevenueMonths: revenue, ExpenseMonths: spent,
	}
	f.Profit = f.Revenue - f.Expenses

	return f
}

// MobileShow counts like the dashboard's cards. Planned expenses of later months aren't in the totals yet.
func MobileShow(r *web.Request) *web.Response {
	today := date.Today(r)

	earned, err := findIncome(r)
	if err != nil {
		return web.Fail(err)
	}
	planned, err := findExpenses(r)
	if err != nil {
		return web.Fail(err)
	}
	company, err := findLedger(r)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Related[models.Alert](models.CurrentUser(r), "alerts").WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	var spent months
	for _, line := range planned.Lines {
		for i, amount := range line.Amounts {
			if i < 12 {
				spent[i] += amount
			}
		}
	}

	llc := figuresOf(models.LLC, "USD", 12, company.Revenue, company.Expenses)
	llc.ProfitMAD = new(company.ProfitMAD.until(12))

	return web.JSON(map[string]any{
		"year":          today.Year,
		"month":         int(today.Month),
		"organizations": []mobileFigures{figuresOf(models.SelfEmployed, models.MAD, int(today.Month), earned.Months, spent), llc},
		"top_clients":   earned.Clients[:min(5, len(earned.Clients))],
		"unread_alerts": unread,
	})
}
