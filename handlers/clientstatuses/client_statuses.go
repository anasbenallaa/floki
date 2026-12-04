package clientstatuses

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateStatuses struct {
	Clients []int64             `json:"clients"`
	Status  models.ClientStatus `json:"status"`
}

func (f *UpdateStatuses) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Clients, rule.Required, rule.Max(1000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.ClientStatuses...)),
	)
}

// Update gives several clients the same status.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateStatuses]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Related[models.Client](models.CurrentUser(r), "clients").
		WhereIn("id", form.Clients).
		Update(r, db.Values{"status": form.Status})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Clients saved")

	return web.RedirectRoute("clients.index")
}
