package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// FindElectricitySetting returns the user's electricity settings, or the defaults until they're saved.
func FindElectricitySetting(ctx context.Context) (models.ElectricitySetting, error) {
	setting, err := model.Related[models.ElectricitySetting](models.CurrentUser(ctx), "electricity_setting").First(ctx)
	if db.IsNotFound(err) {
		return models.DefaultElectricitySetting(), nil
	}

	return setting, err
}

// ElectricityReading is what is typed in for a month.
type ElectricityReading struct {
	Year         int   `json:"year"`
	Month        int   `json:"month"`
	CurrentIndex int64 `json:"current_index"`
	// HouseholdMode is "kwh" for the household's consumption typed in, or "bill" to work it out from the total of
	// its bill. It's "kwh" when left out.
	HouseholdMode string `json:"household_mode"`
	Household     int64  `json:"household"`
	// HouseholdBill is the total with VAT of the household's bill in cents, for the "bill" mode.
	HouseholdBill *int64    `json:"household_bill"`
	ReadOn        date.Date `json:"read_on"`
	// PreviousReadOn is only for the first month, as the others start where the month before them ended.
	PreviousReadOn *date.Date                `json:"previous_read_on"`
	Extras         []models.ElectricityExtra `json:"extras"`
	Notes          *string                   `json:"notes"`
}

// FromBill tells that the household's consumption is worked out from its bill.
func (f *ElectricityReading) FromBill() bool {
	return f.HouseholdMode == models.HouseholdFromBill
}

func (f *ElectricityReading) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HouseholdMode, rule.In(models.HouseholdFromKWh, models.HouseholdFromBill)).Label("household mode"),
		rule.Field(&f.Year, rule.Required, rule.Between(2000, 2100)),
		rule.Field(&f.Month, rule.Required, rule.Between(1, 12)),
		rule.Field(&f.CurrentIndex, rule.Required, rule.Between(0, models.MaxElectricityIndex)).Label("index"),
		rule.Field(&f.Household, rule.When(!f.FromBill(), rule.Required), rule.Between(0, models.MaxElectricityIndex)).Label("household consumption"),
		rule.Field(&f.HouseholdBill, rule.When(f.FromBill(), rule.Required), rule.Between(0, models.MaxElectricityIndex)).Label("household bill"),
		rule.Field(&f.ReadOn, rule.Required).Label("reading date"),
		rule.Field(&f.Extras, rule.Max(12)).Label("extra charges"),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

// ElectricityChain is where a month starts: the month before it, or the starting index without one.
type ElectricityChain struct {
	Previous      *models.ElectricityStatement `json:"previous"`
	PreviousIndex int64                        `json:"previous_index"`
	// PreviousReadOn is nil for the first month, which has it typed in.
	PreviousReadOn *date.Date `json:"previous_read_on"`
	// Following is the month after it, which a new month can't be put before.
	Following *models.ElectricityStatement `json:"following"`
}

// FindElectricityChain returns where a month starts, and the month after it.
func FindElectricityChain(ctx context.Context, year, month int) (ElectricityChain, error) {
	var chain ElectricityChain
	statements := func() *model.Builder[models.ElectricityStatement] {
		return model.Related[models.ElectricityStatement](models.CurrentUser(ctx), "electricity_statements")
	}

	previous, err := statements().WhereRaw("(year, month) < (?, ?)", year, month).
		OrderByDesc("year").OrderByDesc("month").
		First(ctx)
	switch {
	case err == nil:
		chain.Previous, chain.PreviousIndex, chain.PreviousReadOn = &previous, previous.CurrentIndex, &previous.ReadOn
	case db.IsNotFound(err):
		setting, err := FindElectricitySetting(ctx)
		if err != nil {
			return chain, err
		}
		chain.PreviousIndex = setting.StartingIndex
	default:
		return chain, err
	}

	following, err := statements().WhereRaw("(year, month) > (?, ?)", year, month).
		OrderBy("year").OrderBy("month").
		First(ctx)
	switch {
	case err == nil:
		chain.Following = &following
	case !db.IsNotFound(err):
		return chain, err
	}

	return chain, nil
}

// CalculateElectricity fills in a statement with its month, which is new without an ID. The tariff is the one in
// the settings, which the statement keeps from then on.
func CalculateElectricity(ctx context.Context, statement *models.ElectricityStatement, reading ElectricityReading) error {
	var invalid validation.Errors
	isNew := statement.ID == 0

	if !isNew && (reading.Year != statement.Year || reading.Month != statement.Month) {
		invalid.Add("month", "The month of a receipt stays the same. Delete it to record another month.")
	}

	chain, err := FindElectricityChain(ctx, reading.Year, reading.Month)
	if err != nil {
		return err
	}

	if isNew {
		taken, err := model.Related[models.ElectricityStatement](models.CurrentUser(ctx), "electricity_statements").
			WhereEq("year", reading.Year).WhereEq("month", reading.Month).
			Exists(ctx)
		if err != nil {
			return err
		}

		switch {
		case taken:
			invalid.Add("month", "This month has a receipt already.")
		case chain.Following != nil:
			invalid.Add("month", "Months are recorded in order, and a later month has a receipt already.")
		case chain.Previous != nil && !chain.Previous.IsConfirmed():
			invalid.Add("month", "Confirm or delete the month before it first.")
		}
	} else if chain.Following != nil &&
		(reading.CurrentIndex != statement.CurrentIndex || reading.ReadOn != statement.ReadOn) {
		// The month after it starts where this one ends...
		invalid.Add("current_index", "The next month starts at this reading. Delete it to change the reading.")
	}

	previousReadOn := chain.PreviousReadOn
	if previousReadOn == nil {
		if reading.PreviousReadOn == nil {
			invalid.Add("previous_read_on", "The previous reading date field is required.")
		}
		previousReadOn = reading.PreviousReadOn
	}

	if len(invalid) > 0 {
		return &web.InputError{Fields: invalid}
	}

	setting, err := FindElectricitySetting(ctx)
	if err != nil {
		return err
	}

	var householdBill *int64
	if reading.FromBill() {
		householdBill = reading.HouseholdBill
	}

	extras := append([]models.ElectricityExtra{}, reading.Extras...)
	calculation, err := setting.Tariff.V.Calculate(models.ElectricityReading{
		PreviousIndex:  chain.PreviousIndex,
		CurrentIndex:   reading.CurrentIndex,
		Household:      reading.Household,
		HouseholdBill:  householdBill,
		PreviousReadOn: *previousReadOn,
		ReadOn:         reading.ReadOn,
		Extras:         extras,
	})
	var problem models.ElectricityError
	if errors.As(err, &problem) {
		return &web.InputError{Fields: validation.Errors{{Field: problem.Field, Messages: []string{problem.Message}}}}
	}
	if err != nil {
		return err
	}

	statement.Year = reading.Year
	statement.Month = reading.Month
	statement.AccountName = setting.AccountName
	statement.MeterNumber = setting.MeterNumber
	statement.PreviousIndex = chain.PreviousIndex
	statement.CurrentIndex = reading.CurrentIndex
	statement.Household = calculation.Household
	statement.HouseholdMode, statement.HouseholdBill = models.HouseholdFromKWh, nil
	if householdBill != nil {
		statement.HouseholdMode, statement.HouseholdBill = models.HouseholdFromBill, householdBill
	}
	statement.PreviousReadOn = *previousReadOn
	statement.ReadOn = reading.ReadOn
	statement.Extras = db.NewJSON(extras)
	statement.Notes = reading.Notes
	statement.Total = calculation.Total
	statement.Calculation = db.NewJSON(calculation)
	if statement.Status == "" {
		statement.Status = models.DraftElectricity
	}

	return nil
}

// ConfirmElectricity locks a statement, which can't be changed until it's reopened.
func ConfirmElectricity(ctx context.Context, statement *models.ElectricityStatement) {
	statement.Status = models.ConfirmedElectricity
	if statement.ConfirmedAt == nil {
		statement.ConfirmedAt = new(date.Now(ctx).UTC().Truncate(time.Second))
	}
}

// AssignElectricityReference gives a new statement the time that it's made as its reference, in the time zone of the
// owner. A user who made another one in the same second gets the next second.
func AssignElectricityReference(ctx context.Context, statement *models.ElectricityStatement) error {
	zone, err := models.ElectricityLocation()
	if err != nil {
		return err
	}

	at := date.Now(ctx).In(zone)
	for {
		reference := models.ElectricityReference(at)
		taken, err := model.Related[models.ElectricityStatement](models.CurrentUser(ctx), "electricity_statements").
			WhereEq("reference", reference).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !taken {
			statement.Reference = reference

			return nil
		}

		at = at.Add(time.Second)
	}
}
