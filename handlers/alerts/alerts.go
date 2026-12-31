package alerts

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Unread bool `json:"unread"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Related[models.Alert](models.CurrentUser(r), "alerts").Latest("id")
	if filters.Unread {
		query = query.WhereNull("read_at")
	}

	alerts, err := query.CursorPaginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(alerts)
}

// Update marks an alert as read and opens the page it's about.
func Update(r *web.Request) *web.Response {
	alert, err := model.Related[models.Alert](models.CurrentUser(r), "alerts").FromRoute(r, "alert")
	if err != nil {
		return web.Fail(err)
	}

	if alert.ReadAt == nil {
		if err := model.Update(r, &alert, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	if strings.HasPrefix(alert.URL, "/income/invoice-exports/") {
		// A download isn't a page, so the browser opens it itself...
		return inertia.Location(alert.URL)
	}

	return web.Redirect(alert.URL)
}
