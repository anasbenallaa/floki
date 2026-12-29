package searchresults

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/search"
)

type MobileSearch struct {
	Q string `json:"q"`
}

func (f *MobileSearch) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Q, rule.Required, rule.Max(100)))
}

// mobileSources leave out the vault and everything else that the mobile API doesn't open yet.
var mobileSources = []search.Source{
	search.In("Clients", clients),
	search.In("Income", incomes),
	search.In("LLC transactions", transactions),
	search.In("Invoices", invoices),
	search.In("Expenses", expenseSheets),
}

func MobileIndex(r *web.Request) *web.Response {
	params, err := r.Query[MobileSearch]()
	if err != nil {
		return web.Fail(err)
	}

	groups := []search.Group{}
	for _, find := range mobileSources {
		group, err := find(r, strings.TrimSpace(params.Q))
		if err != nil {
			return web.Fail(err)
		}
		for i := range group.Entries {
			group.Entries[i].Keywords = nil
		}
		groups = append(groups, group)
	}

	return web.JSON(map[string]any{"groups": groups})
}
