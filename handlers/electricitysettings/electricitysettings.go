package electricitysettings

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateSettings struct {
	AccountName   string                   `json:"account_name"`
	MeterNumber   *string                  `json:"meter_number"`
	StartingIndex int64                    `json:"starting_index"`
	Tariff        models.ElectricityTariff `json:"tariff"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AccountName, rule.Required, rule.Max(120)).Label("name"),
		rule.Field(&f.MeterNumber, rule.Max(64)).Label("meter number"),
		rule.Field(&f.StartingIndex, rule.Required, rule.Between(0, models.MaxElectricityIndex)).Label("starting index"),
		rule.Field(&f.Tariff, rule.Required),
	)
}

func Edit(r *web.Request) *web.Response {
	setting, err := actions.FindElectricitySetting(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Electricity settings"})

	return inertia.Render("settings/Electricity", inertia.Props{
		"setting":  setting,
		"defaults": models.DefaultElectricityTariff(),
	})
}

// Update changes what the next receipts are calculated with. The saved ones keep their own tariff.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if problems := form.Tariff.Problems(); len(problems) > 0 {
		return web.InvalidErrors(problems)
	}

	_, _, err = model.UpdateOrCreate[models.ElectricitySetting](r,
		db.Values{"user_id": models.CurrentUser(r).ID},
		db.Values{
			"account_name":   form.AccountName,
			"meter_number":   form.MeterNumber,
			"starting_index": form.StartingIndex,
			"tariff":         db.NewJSON(form.Tariff),
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Electricity settings saved")

	return web.RedirectRoute("electricity-settings.edit")
}
