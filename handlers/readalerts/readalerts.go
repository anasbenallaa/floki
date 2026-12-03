package readalerts

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Store marks all of the user's alerts as read.
func Store(r *web.Request) *web.Response {
	_, err := model.Related[models.Alert](models.CurrentUser(r), "alerts").
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
