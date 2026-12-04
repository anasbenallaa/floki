package unreadalerts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type unread struct {
	Count int `json:"count"`
	// Latest is empty when there are none.
	Latest []models.Alert `json:"latest"`
}

// Index answers the pages that are open, which keep asking for new alerts.
func Index(r *web.Request) *web.Response {
	// It may come right before the page that shows what was flashed...
	r.Session().Reflash()

	alerts := model.Related[models.Alert](models.CurrentUser(r), "alerts").WhereNull("read_at")

	count, err := alerts.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	latest, err := alerts.Latest("id").Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(unread{count, latest})
}
