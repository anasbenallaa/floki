package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/models"
)

// householdBill is what the whole household pays for a consumption, with its sub-meter out of the picture.
func householdBill(t *testing.T, tariff models.ElectricityTariff, household int64, days int) int64 {
	t.Helper()

	tariff.FeeShare, tariff.TPPANShare = 10_000, 10_000

	return calculateElectricity(t, tariff, 0, household, household, days).Total
}

// fromBill works the consumption back from a bill, as a receipt with the sub-meter at its own consumption does.
func fromBill(t *testing.T, tariff models.ElectricityTariff, bill int64, days int, own int64) (int64, models.HouseholdSource) {
	t.Helper()

	household, source, err := tariff.HouseholdFromBill(bill, days, own)
	if err != nil {
		t.Fatal(err)
	}

	return household, source
}

func TestTheBillOfOctoberGoesBackToTheHouseholdOfOctober(t *testing.T) {
	tariff := models.DefaultElectricityTariff()

	// 272 kWh in 31 days: 317.59 of energy and TPPAN 38.90 and 21.51 of fees, which is what the distributor bills.
	bill := householdBill(t, tariff, 272_000, 31)
	assertCents(t, "the bill of the household", bill, 37800)

	household, source := fromBill(t, tariff, bill, 31, 0)
	assertCents(t, "the household", household, 272_000)
	assertCents(t, "the difference", source.Difference, 0)
	assertCents(t, "the bill again", source.Computed, 37800)
	if !source.Exact {
		t.Error("an exact bill should be exact")
	}
	assertCents(t, "the parts", source.Energy+source.Fees+source.TPPAN+source.VAT, 37800)
	assertCents(t, "the TPPAN", source.TPPAN, 3890)
	assertCents(t, "the fees without VAT", source.Fees, 1792)
}

func TestTheBillGivesTheReceiptOfNaima(t *testing.T) {
	tariff := models.DefaultElectricityTariff()

	// Only the bill is typed in, with the sub-meter's 85 kWh, and the household's 272 kWh are found from the bill.
	c, err := tariff.Calculate(models.ElectricityReading{
		CurrentIndex:   85_000,
		HouseholdBill:  new(int64(37800)),
		PreviousReadOn: date.Date{Year: 2026, Month: time.September, Day: 30},
		ReadOn:         date.Date{Year: 2026, Month: time.October, Day: 31},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertCents(t, "the household", c.Household, 272_000)
	assertCents(t, "the tranche", int64(c.Tranche), 4)
	assertCents(t, "energy", c.Energy[0].TTC, 9925)
	assertCents(t, "TPPAN", c.TPPAN.Amount, 1945)
	assertCents(t, "fees", c.Fixed.Amount, 1077)
	assertCents(t, "total", c.Total, 12947)
	if c.HouseholdSource == nil || c.HouseholdSource.Bill != 37800 || !c.HouseholdSource.Exact {
		t.Errorf("the source is %+v", c.HouseholdSource)
	}
}

// The bill of a consumption goes back to a consumption that costs the same, which is the same one when it's the
// roundest of them. The others are within the Wh that the cent takes, which is 11 Wh in the cheapest tranche.
func TestBillsGoBackToTheirHousehold(t *testing.T) {
	tariff := models.DefaultElectricityTariff()
	const tolerance = 15

	for _, days := range []int{30, 31} {
		for _, household := range []int64{
			0, 1_000, 50_000, 100_000, 100_001, 150_000, 157_000, 199_999, 200_000, 206_666, 206_667, 209_999, 210_000,
			210_001, 272_000, 272_500, 309_999, 310_000, 310_001, 399_000, 509_999, 510_000, 510_001, 800_000, 2_500_000,
		} {
			t.Run(fmt.Sprintf("%d days %d Wh", days, household), func(t *testing.T) {
				bill := householdBill(t, tariff, household, days)
				found, source := fromBill(t, tariff, bill, days, 0)

				assertCents(t, "the bill of what's found", householdBill(t, tariff, found, days), bill)
				assertCents(t, "the difference", source.Difference, 0)
				if diff := found - household; diff > tolerance || diff < -tolerance {
					t.Errorf("found %d Wh for %d Wh, which is %d Wh away", found, household, diff)
				}
				if household%1000 == 0 && found != household {
					t.Errorf("found %d Wh for the whole %d kWh", found, household/1000)
				}
			})
		}
	}
}

func TestTheTPPANAndTheTranchesChangeTheBillInSteps(t *testing.T) {
	tariff := models.DefaultElectricityTariff()

	// At 31 days the household is exempt up to 206.666 kWh, and a Wh above pays the TPPAN from the first kWh.
	exempt := householdBill(t, tariff, 206_666, 31)
	taxed := householdBill(t, tariff, 206_667, 31)
	if taxed-exempt < 2000 {
		t.Fatalf("the TPPAN goes from %d to %d", exempt, taxed)
	}

	// A bill between them has no household, so the closest of the two is taken, and what's left is the difference.
	near := exempt + 100
	household, source := fromBill(t, tariff, near, 31, 0)
	if household < 206_640 || household > 206_666 {
		t.Errorf("the household below the step is %d", household)
	}
	assertCents(t, "the difference", source.Difference, 100)
	if source.Exact {
		t.Error("a bill between two steps isn't exact")
	}

	far := taxed - 100
	household, source = fromBill(t, tariff, far, 31, 0)
	if household < 206_667 || household > 206_690 {
		t.Errorf("the household above the step is %d", household)
	}
	assertCents(t, "the difference", source.Difference, -100)

	// As far from one as from the other, the lower is taken...
	middle := exempt + (taxed-exempt)/2
	if (taxed-exempt)%2 == 0 {
		household, source = fromBill(t, tariff, middle, 31, 0)
		if household > 206_666 {
			t.Errorf("a middle bill took %d Wh, above the step", household)
		}
	}
}

func TestTheHouseholdIsNeverBelowTheSubMeter(t *testing.T) {
	tariff := models.DefaultElectricityTariff()

	// 70 kWh cost 83.56 DH on a bill, and with the sub-meter at 85 kWh the household can't have used so little...
	bill := householdBill(t, tariff, 70_000, 30)
	_, _, err := tariff.HouseholdFromBill(bill, 30, 85_000)
	assertElectricityError(t, err, "household_bill")

	// A bill just right for the sub-meter alone is its own consumption.
	bill = householdBill(t, tariff, 85_000, 30)
	household, _ := fromBill(t, tariff, bill, 30, 85_000)
	assertCents(t, "the household", household, 85_000)

	// And a household that used more than the sub-meter has what's above it.
	bill = householdBill(t, tariff, 90_000, 30)
	household, _ = fromBill(t, tariff, bill, 30, 85_000)
	assertCents(t, "the household", household, 90_000)
}

func TestBillsBelowTheFixedFeesAreRefused(t *testing.T) {
	tariff := models.DefaultElectricityTariff()

	for _, bill := range []int64{0, 2150} {
		_, _, err := tariff.HouseholdFromBill(bill, 30, 0)
		assertElectricityError(t, err, "household_bill")
	}

	// The fixed fees alone are a household that used nothing...
	household, source := fromBill(t, tariff, 2151, 30, 0)
	assertCents(t, "the household", household, 0)
	assertCents(t, "the difference", source.Difference, 0)

	_, _, err := tariff.HouseholdFromBill(1<<60, 30, 0)
	assertElectricityError(t, err, "household_bill")

	// Calculating a receipt fails the same way, on the field of the bill.
	_, err = tariff.Calculate(models.ElectricityReading{
		HouseholdBill:  new(int64(1000)),
		PreviousReadOn: date.Date{Year: 2026, Month: time.September, Day: 30},
		ReadOn:         date.Date{Year: 2026, Month: time.October, Day: 31},
	})
	assertElectricityError(t, err, "household_bill")
}

func TestTheBillFollowsTheTariffOfTheMonth(t *testing.T) {
	tariff := models.DefaultElectricityTariff()
	tariff.VATRate = 1000
	tariff.TPPANEnabled = false
	tariff.DayBasis = 28

	for _, household := range []int64{120_000, 272_000, 600_000} {
		bill := householdBill(t, tariff, household, 31)
		found, _ := fromBill(t, tariff, bill, 31, 0)
		assertCents(t, "the bill of what's found", householdBill(t, tariff, found, 31), bill)
		if found != household {
			t.Errorf("found %d Wh for %d Wh", found, household)
		}
	}
}

func assertElectricityError(t *testing.T, err error, field string) {
	t.Helper()

	problem, ok := err.(models.ElectricityError)
	if !ok || problem.Field != field {
		t.Errorf("the error is %v, want one on %s", err, field)
	}
}
