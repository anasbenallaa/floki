package migrations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// addFeeShareToElectricityTariffs puts the 50% fee share on settings that were saved before it existed, and
// recalculates draft receipts with it. Confirmed receipts keep the amounts they were saved with.
//
// It reads the tables with rows of its own, as the models have columns that later migrations add.
func addFeeShareToElectricityTariffs(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		update electricity_settings
		set tariff = jsonb_set(tariff, '{fee_share}', '5000')
		where tariff->'fee_share' is null`)
	if err != nil {
		return err
	}

	type draft struct {
		ID             int64
		UserID         int64
		PreviousIndex  int64
		CurrentIndex   int64
		Household      int64
		PreviousReadOn date.Date
		ReadOn         date.Date
		Extras         db.JSON[[]models.ElectricityExtra]
	}

	drafts, err := db.Select[draft](ctx, `
		select id, user_id, previous_index, current_index, household, previous_read_on, read_on, extras
		from electricity_statements
		where status = 'draft'`)
	if err != nil {
		return err
	}

	for _, d := range drafts {
		tariff := models.DefaultElectricityTariff()
		saved, err := db.Select[struct {
			Tariff db.JSON[models.ElectricityTariff]
		}](ctx,
			`select tariff from electricity_settings where user_id = $1`, d.UserID)
		if err != nil {
			return err
		}
		if len(saved) > 0 {
			tariff = saved[0].Tariff.V
		}

		calculation, err := tariff.Calculate(models.ElectricityReading{
			PreviousIndex:  d.PreviousIndex,
			CurrentIndex:   d.CurrentIndex,
			Household:      d.Household,
			PreviousReadOn: d.PreviousReadOn,
			ReadOn:         d.ReadOn,
			Extras:         append([]models.ElectricityExtra{}, d.Extras.V...),
		})
		if err != nil {
			return err
		}

		_, err = db.Exec(ctx, `update electricity_statements set total = $1, calculation = $2 where id = $3`,
			calculation.Total, db.NewJSON(calculation), d.ID)
		if err != nil {
			return err
		}
	}

	return nil
}
