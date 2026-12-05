package electricity

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SaveStatement struct {
	actions.ElectricityReading

	// Confirm locks the month once it's saved.
	Confirm bool `json:"confirm"`
}

// Month is the one that a new receipt is for.
type Month struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

func Index(r *web.Request) *web.Response {
	statements, err := model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
		OrderByDesc("year").OrderByDesc("month").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	setting, err := actions.FindElectricitySetting(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Electricity"})

	return inertia.Render("electricity/Index", inertia.Props{
		"statements":   statements,
		"account_name": setting.AccountName,
	})
}

// Create starts with the month after the latest one, or the last month without any.
func Create(r *web.Request) *web.Response {
	month, err := nextMonth(r)
	if err != nil {
		return web.Fail(err)
	}

	chain, err := actions.FindElectricityChain(r, month.Year, month.Month)
	if err != nil {
		return web.Fail(err)
	}

	setting, err := actions.FindElectricitySetting(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "New electricity receipt"})

	return inertia.Render("electricity/Edit", inertia.Props{
		"statement":   nil,
		"month":       month,
		"chain":       chain,
		"readOn":      defaultReadOn(r, month, chain, setting.Tariff.V.DayBasis),
		"dayBasis":    setting.Tariff.V.DayBasis,
		"accountName": setting.AccountName,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveStatement]()
	if err != nil {
		return web.Fail(err)
	}

	var statement models.ElectricityStatement
	if err := actions.CalculateElectricity(r, &statement, form.ElectricityReading); err != nil {
		return web.Fail(err)
	}
	if form.Confirm {
		actions.ConfirmElectricity(r, &statement)
	}

	if err := model.CreateRelated(r, models.CurrentUser(r), "electricity_statements", &statement); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Receipt "+saved(statement))

	return web.RedirectRoute("electricity.edit", "statement", statement.ID)
}

func Edit(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	chain, err := actions.FindElectricityChain(r, statement.Year, statement.Month)
	if err != nil {
		return web.Fail(err)
	}

	setting, err := actions.FindElectricitySetting(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Electricity " + Reference(statement)})

	return inertia.Render("electricity/Edit", inertia.Props{
		"statement":   statement,
		"month":       Month{statement.Year, statement.Month},
		"chain":       chain,
		"readOn":      statement.ReadOn,
		"dayBasis":    setting.Tariff.V.DayBasis,
		"accountName": setting.AccountName,
	})
}

func Update(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if statement.IsConfirmed() {
		return web.Invalid("status", "Reopen this receipt to change it.")
	}

	form, err := r.Validate[SaveStatement]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CalculateElectricity(r, &statement, form.ElectricityReading); err != nil {
		return web.Fail(err)
	}
	if form.Confirm {
		actions.ConfirmElectricity(r, &statement)
	}

	if err := model.Save(r, &statement); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Receipt "+saved(statement))

	return web.RedirectRoute("electricity.edit", "statement", statement.ID)
}

// Destroy only deletes the latest month, as the next one starts where it ends.
func Destroy(r *web.Request) *web.Response {
	statement, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	chain, err := actions.FindElectricityChain(r, statement.Year, statement.Month)
	if err != nil {
		return web.Fail(err)
	}
	if chain.Following != nil {
		return web.Invalid("status", "Delete the later months before this one.")
	}

	if err := model.Delete(r, &statement); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Receipt deleted")

	return web.RedirectRoute("electricity.index")
}

// Reference is how the console names receipts, like ELE-2026-09.
func Reference(statement models.ElectricityStatement) string {
	return fmt.Sprintf("ELE-%d-%02d", statement.Year, statement.Month)
}

func find(r *web.Request) (models.ElectricityStatement, error) {
	return model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
		FromRoute(r, "statement")
}

func saved(statement models.ElectricityStatement) string {
	if statement.IsConfirmed() {
		return "confirmed"
	}

	return "saved"
}

func nextMonth(r *web.Request) (Month, error) {
	var month Month
	if err := r.QueryInto(&month); err != nil {
		return month, err
	}
	if month.Year >= 2000 && month.Year <= 2100 && month.Month >= 1 && month.Month <= 12 {
		return month, nil
	}

	latest, err := model.Related[models.ElectricityStatement](models.CurrentUser(r), "electricity_statements").
		OrderByDesc("year").OrderByDesc("month").
		Limit(1).
		Get(r)
	if err != nil {
		return month, err
	}

	today := date.Today(r)
	start := date.Date{Year: today.Year, Month: today.Month, Day: 1}.AddMonths(-1)
	if len(latest) > 0 {
		start = date.Date{Year: latest[0].Year, Month: time.Month(latest[0].Month), Day: 1}.AddMonths(1)
	}

	return Month{start.Year, int(start.Month)}, nil
}

// defaultReadOn is today for the current month, and the last day of an earlier one. It's never before the previous
// reading, which it then follows by the days of the tariff.
func defaultReadOn(r *web.Request, month Month, chain actions.ElectricityChain, dayBasis int) date.Date {
	today := date.Today(r)
	readOn := date.Date{Year: month.Year, Month: time.Month(month.Month), Day: 1}.AddMonths(1).AddDays(-1)
	if today.Year == month.Year && int(today.Month) == month.Month {
		readOn = today
	}

	if chain.PreviousReadOn != nil && !chain.PreviousReadOn.Before(readOn) {
		readOn = chain.PreviousReadOn.AddDays(dayBasis)
	}

	return readOn
}
