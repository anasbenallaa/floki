package feature_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/models"
)

// The examples are the ones that the console of the owner is tested with.
func calculateElectricity(t *testing.T, tariff models.ElectricityTariff, previous, current, household int64, days int) models.ElectricityCalculation {
	t.Helper()

	readOn := date.Date{Year: 2026, Month: time.September, Day: 30}
	calculation, err := tariff.Calculate(models.ElectricityReading{
		PreviousIndex:  previous,
		CurrentIndex:   current,
		Household:      household,
		PreviousReadOn: readOn.AddDays(-days),
		ReadOn:         readOn,
	})
	if err != nil {
		t.Fatal(err)
	}

	return calculation
}

func assertCents(t *testing.T, name string, got, want int64) {
	t.Helper()

	if got != want {
		t.Errorf("%s is %d, want %d", name, got, want)
	}
}

func TestElectricityStaysInTheFirstTranche(t *testing.T) {
	c := calculateElectricity(t, models.DefaultElectricityTariff(), 0, 84_700, 84_700, 30)

	assertCents(t, "tranche", int64(c.Tranche), 1)
	assertCents(t, "energy", int64(len(c.Energy)), 1)
	assertCents(t, "energy HT", c.Energy[0].HT, 6359)
	assertCents(t, "energy VAT", c.Energy[0].VAT, 1272)
	assertCents(t, "HT", c.HT, 8151)
	assertCents(t, "VAT", c.VAT, 1631)
	assertCents(t, "total", c.Total, 9782)
	if !c.TPPAN.Exempt || c.TPPAN.Amount != 0 {
		t.Errorf("the TPPAN is %+v, want it exempt", c.TPPAN)
	}
}

func TestElectricityFixedFeesAddUpLineByLine(t *testing.T) {
	c := calculateElectricity(t, models.DefaultElectricityTariff(), 84_700, 84_700, 84_700, 30)

	assertCents(t, "energy lines", int64(len(c.Energy)), 0)
	assertCents(t, "total", c.Total, 2151)
}

func TestElectricityPricesEveryProgressiveTranche(t *testing.T) {
	c := calculateElectricity(t, models.DefaultElectricityTariff(), 0, 157_000, 157_000, 30)

	assertCents(t, "tranche", int64(c.Tranche), 3)
	assertCents(t, "lines", int64(len(c.Energy)), 3)
	assertCents(t, "first", c.Energy[0].HT, 7508)
	assertCents(t, "second", c.Energy[1].HT, 4472)
	assertCents(t, "third", c.Energy[2].HT, 626)
	assertCents(t, "third quantity", c.Energy[2].Quantity, 7000)
	assertCents(t, "VAT", c.Energy[0].VAT+c.Energy[1].VAT+c.Energy[2].VAT, 2521)
	assertCents(t, "total", c.Total, 17278)
}

func TestElectricityPricesAllOfASelectiveTranche(t *testing.T) {
	c := calculateElectricity(t, models.DefaultElectricityTariff(), 0, 247_000, 247_000, 30)

	assertCents(t, "tranche", int64(c.Tranche), 4)
	assertCents(t, "energy TTC", c.Energy[0].TTC, 28840)
	assertCents(t, "household TPPAN", c.TPPAN.Household, 3440)
	assertCents(t, "TPPAN", c.TPPAN.Amount, 1720)
	assertCents(t, "HT", c.HT, 27545)
	assertCents(t, "total", c.Total, 32711)
}

func TestTheHouseholdChoosesTheTranche(t *testing.T) {
	c := calculateElectricity(t, models.DefaultElectricityTariff(), 84_700, 100_200, 322_000, 31)

	assertCents(t, "tranche", int64(c.Tranche), 5)
	assertCents(t, "consumption", c.Consumption, 15_500)
	assertCents(t, "energy HT", c.Energy[0].HT, 1785)
	assertCents(t, "energy TTC", c.Energy[0].TTC, 2142)
	assertCents(t, "first band", c.TPPAN.Bands[0].Amount, 1033)
	assertCents(t, "second band", c.TPPAN.Bands[1].Amount, 1550)
	assertCents(t, "last band", c.TPPAN.Bands[2].Amount, 2307)
	assertCents(t, "household TPPAN", c.TPPAN.Household, 4890)
	assertCents(t, "TPPAN", c.TPPAN.Amount, 2445)
	assertCents(t, "total", c.Total, 6738)

	c = calculateElectricity(t, models.DefaultElectricityTariff(), 0, 85_000, 322_000, 30)

	assertCents(t, "energy TTC", c.Energy[0].TTC, 11744)
	assertCents(t, "household TPPAN", c.TPPAN.Household, 4940)
	assertCents(t, "TPPAN", c.TPPAN.Amount, 2470)
	assertCents(t, "total", c.Total, 16365)
}

func TestElectricityThresholdsFollowTheDays(t *testing.T) {
	tariff := models.DefaultElectricityTariff()

	assertCents(t, "tranche on 30 days", int64(calculateElectricity(t, tariff, 0, 1000, 315_000, 30).Tranche), 5)
	assertCents(t, "tranche on 31 days", int64(calculateElectricity(t, tariff, 0, 1000, 315_000, 31).Tranche), 4)
	assertCents(t, "tranche at its limit", int64(calculateElectricity(t, tariff, 0, 1000, 210_000, 30).Tranche), 3)
	assertCents(t, "tranche above its limit", int64(calculateElectricity(t, tariff, 0, 1000, 210_001, 30).Tranche), 4)

	if !calculateElectricity(t, tariff, 0, 1000, 206_666, 31).TPPAN.Exempt {
		t.Error("206.666 kWh in 31 days should be exempt")
	}
	if calculateElectricity(t, tariff, 0, 1000, 206_667, 31).TPPAN.Exempt {
		t.Error("206.667 kWh in 31 days should pay the TPPAN")
	}
}

func TestAnOddTPPANCentStaysOnTheReceipt(t *testing.T) {
	c := calculateElectricity(t, models.DefaultElectricityTariff(), 0, 1000, 200_050, 30)

	assertCents(t, "household TPPAN", c.TPPAN.Household, 2501)
	assertCents(t, "TPPAN", c.TPPAN.Amount, 1251)
}

func TestElectricityExtrasAndTPPANSettings(t *testing.T) {
	tariff := models.DefaultElectricityTariff()
	readOn := date.Date{Year: 2026, Month: time.September, Day: 30}
	c, err := tariff.Calculate(models.ElectricityReading{
		CurrentIndex:   84_700,
		Household:      84_700,
		PreviousReadOn: readOn.AddDays(-30),
		ReadOn:         readOn,
		Extras:         []models.ElectricityExtra{{Label: "Lamp", Amount: 1001}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertCents(t, "total with an extra", c.Total, 10783)

	tariff.TPPANEnabled = false
	assertCents(t, "total without TPPAN", calculateElectricity(t, tariff, 0, 247_000, 247_000, 30).Total, 30991)

	tariff.TPPANEnabled = true
	tariff.TPPANShare = 10000
	assertCents(t, "full TPPAN", calculateElectricity(t, tariff, 0, 247_000, 247_000, 30).TPPAN.Amount, 3440)
}

func TestElectricityReadingsAreChecked(t *testing.T) {
	tariff := models.DefaultElectricityTariff()
	readOn := date.Date{Year: 2026, Month: time.September, Day: 30}

	for field, reading := range map[string]models.ElectricityReading{
		"current_index": {PreviousIndex: 2000, CurrentIndex: 1000, Household: 5000, PreviousReadOn: readOn.AddDays(-30), ReadOn: readOn},
		"household":     {CurrentIndex: 5000, Household: 4999, PreviousReadOn: readOn.AddDays(-30), ReadOn: readOn},
		"read_on":       {CurrentIndex: 5000, Household: 5000, PreviousReadOn: readOn, ReadOn: readOn},
	} {
		_, err := tariff.Calculate(reading)
		var invalid models.ElectricityError
		if !errors.As(err, &invalid) || invalid.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
}
