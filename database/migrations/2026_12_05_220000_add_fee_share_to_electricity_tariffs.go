package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// addFeeShareToElectricityTariffs puts the 50% fee share on settings that were saved before it existed, and
// recalculates draft receipts with it. Confirmed receipts keep the amounts they were saved with.
func addFeeShareToElectricityTariffs(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		update electricity_settings
		set tariff = jsonb_set(tariff, '{fee_share}', '5000')
		where tariff->'fee_share' is null`)
	if err != nil {
		return err
	}

	drafts, err := model.Query[models.ElectricityStatement]().
		WhereEq("status", models.DraftElectricity).
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range drafts {
		if err := recalculateDraft(ctx, &drafts[i]); err != nil {
			return err
		}
	}

	return nil
}

func recalculateDraft(ctx context.Context, statement *models.ElectricityStatement) error {
	setting, err := model.Query[models.ElectricitySetting]().WhereEq("user_id", statement.UserID).First(ctx)
	if db.IsNotFound(err) {
		setting = models.DefaultElectricitySetting()
	} else if err != nil {
		return err
	}

	calculation, err := setting.Tariff.V.Calculate(models.ElectricityReading{
		PreviousIndex:  statement.PreviousIndex,
		CurrentIndex:   statement.CurrentIndex,
		Household:      statement.Household,
		PreviousReadOn: statement.PreviousReadOn,
		ReadOn:         statement.ReadOn,
		Extras:         append([]models.ElectricityExtra{}, statement.Extras.V...),
	})
	if err != nil {
		return err
	}

	return model.Update(ctx, statement, db.Values{
		"total":       calculation.Total,
		"calculation": db.NewJSON(calculation),
	})
}
