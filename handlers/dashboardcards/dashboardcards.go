package dashboardcards

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SaveCards struct {
	Cards []models.DashboardCard `json:"cards"`
}

func (f *SaveCards) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Cards, rule.Required, rule.Max(len(models.DefaultDashboard))),
	)
}

// Update saves the order, sizes and visibility of the cards on the dashboard.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SaveCards]()
	if err != nil {
		return web.Fail(err)
	}

	layout := models.DashboardLayout(new(db.NewJSON(form.Cards)))

	if err := model.Update(r, models.CurrentUser(r), db.Values{"dashboard_cards": db.NewJSON(layout)}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

// Destroy puts the dashboard back the way it started.
func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r), db.Values{"dashboard_cards": nil}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Dashboard reset")

	return web.RedirectRoute("dashboard")
}
