package dashboard

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/monitors"
	"app/models"
	"app/services"
)

// shows has the props that each card shows, which hidden cards don't load.
var shows = map[models.DashboardCardID][]string{
	models.OverviewCard: {"income", "expenses", "ledger"},
	models.IncomeCard:   {"income"},
	models.ClientsCard:  {"income"},
	models.CashFlowCard: {"income", "expenses"},
	models.ExpensesCard: {"expenses"},
	models.SpendingCard: {"expenses"},
	models.LLCCard:      {"ledger"},
	models.UptimeCard:   {"uptime"},
	models.VaultCard:    {"logins"},
}

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Home"})

	cards := models.DashboardLayout(models.CurrentUser(r).DashboardCards)
	isConnected := services.From(r).UptimeKuma.IsConnected()

	// Uptime Kuma may be slow to answer, so the other cards don't wait for it...
	loaders := map[string]*inertia.Prop{
		"income":   inertia.Defer(findIncome, "money"),
		"expenses": inertia.Defer(findExpenses, "money"),
		"ledger":   inertia.Defer(findLedger, "money"),
		"logins":   inertia.Defer(findShortcuts, "vault"),
	}
	if isConnected {
		loaders["uptime"] = inertia.Defer(monitors.FindUptime, "uptime")
	}

	props := inertia.Props{"cards": cards, "uptimeConnected": isConnected}
	for _, card := range cards {
		for _, name := range shows[card.ID] {
			if loader, ok := loaders[name]; ok && !card.Hidden {
				props[name] = loader
			}
		}
	}

	return inertia.Render("Dashboard", props)
}

// shortcut is a login without its secrets, which the vault lists even while it's locked.
type shortcut struct {
	ID       int64             `json:"id"`
	Websites db.JSON[[]string] `json:"websites"`
	Username *string           `json:"username"`
}

// findShortcuts starts with the logins that changed last, which are likely the ones in use.
func findShortcuts(ctx context.Context) ([]shortcut, error) {
	return model.Related[models.Login](models.CurrentUser(ctx), "logins").
		OrderByDesc("updated_at").OrderByDesc("id").
		Select("id", "websites", "username").
		Get[shortcut](ctx)
}
