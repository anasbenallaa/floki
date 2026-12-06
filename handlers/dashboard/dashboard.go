package dashboard

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/monitors"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Home"})

	cards := models.DashboardLayout(models.CurrentUser(r).DashboardCards)
	isConnected := services.From(r).UptimeKuma.IsConnected()

	// The numbers of the year are in the header, so the money always loads. Uptime Kuma may be slow to answer, so
	// the other cards don't wait for it...
	props := inertia.Props{
		"cards":           cards,
		"uptimeConnected": isConnected,
		"income":          inertia.Defer(findIncome, "money"),
		"expenses":        inertia.Defer(findExpenses, "money"),
		"ledger":          inertia.Defer(findLedger, "money"),
	}
	if isConnected && isShown(cards, models.UptimeCard) {
		props["uptime"] = inertia.Defer(monitors.FindUptime, "uptime")
	}
	if isShown(cards, models.VaultCard) {
		props["logins"] = inertia.Defer(findShortcuts, "vault")
	}

	return inertia.Render("Dashboard", props)
}

// isShown tells whether the card is on the dashboard, as hidden cards don't load what they show.
func isShown(cards []models.DashboardCard, id models.DashboardCardID) bool {
	return slices.ContainsFunc(cards, func(card models.DashboardCard) bool {
		return card.ID == id && !card.Hidden
	})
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
