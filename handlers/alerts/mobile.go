package alerts

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type mobileAlert struct {
	models.Alert
	URL string `json:"url"`
}

func MobileIndex(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Related[models.Alert](user, "alerts").Latest("id").Limit(100)
	if filters.Unread {
		query = query.WhereNull("read_at")
	}
	alerts, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Related[models.Alert](user, "alerts").WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	list := []mobileAlert{}
	for _, alert := range alerts {
		list = append(list, mobileAlert{alert, alert.URL})
	}

	return web.JSON(map[string]any{"alerts": list, "unread": unread})
}

func MobileUpdate(r *web.Request) *web.Response {
	alert, err := model.Related[models.Alert](models.CurrentUser(r), "alerts").FromRoute(r, "alert")
	if err != nil {
		return web.Fail(err)
	}
	if alert.ReadAt == nil {
		if err := model.Update(r, &alert, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(mobileAlert{alert, alert.URL})
}

func MobileReadAll(r *web.Request) *web.Response {
	_, err := model.Related[models.Alert](models.CurrentUser(r), "alerts").
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
