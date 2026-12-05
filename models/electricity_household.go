package models

import (
	"fmt"
	"sort"

	"go.laravel.com/date"
)

// How the household's consumption is known: typed in, or worked out from the total of its bill.
const (
	HouseholdFromKWh  = "kwh"
	HouseholdFromBill = "bill"
)

// HouseholdSource tells where the household's consumption of a receipt comes from, when it was worked out from the
// household's bill instead of being typed in. Amounts are in cents.
type HouseholdSource struct {
	// Bill is the total with VAT that was typed in.
	Bill int64 `json:"bill"`
	// Computed is the bill of the household for the consumption that was found, which is the bill without a difference.
	Computed   int64 `json:"computed"`
	Difference int64 `json:"difference"`
	Exact      bool  `json:"exact"`
	// Energy and Fees are without VAT, which is apart, and the TPPAN has none. The four add up to the computed bill.
	Energy int64 `json:"energy"`
	TPPAN  int64 `json:"tppan"`
	Fees   int64 `json:"fees"`
	VAT    int64 `json:"vat"`
}

// householdBill is what the whole household pays for a consumption, as on its own bill: nothing is shared.
func (t ElectricityTariff) householdBill(household int64, days int) (ElectricityCalculation, error) {
	t.FeeShare, t.TPPANShare = 10_000, 10_000
	readOn := date.Date{Year: 2000, Month: 1, Day: 1}.AddDays(days)

	return t.Calculate(ElectricityReading{
		CurrentIndex:   household,
		Household:      household,
		PreviousReadOn: date.Date{Year: 2000, Month: 1, Day: 1},
		ReadOn:         readOn,
	})
}

// HouseholdFromBill works back from the total of a household's bill, with VAT, to what the household used, as far as
// the bill of that consumption (see Calculate with the shares at 100%) goes. It is a search over whole Wh, as the
// bill goes up with the consumption, in steps where a tranche starts or the TPPAN does:
//
//   - The smallest consumption that costs at least the bill is found, and the one before it. The closer one wins, and
//     the lower one when they are as close as each other. That's the exact one when there is one.
//   - Many Wh cost the same cent, so the consumption is picked in what costs the same as the one found: a whole kWh if
//     there is one, then a multiple of 100 Wh, then of 10, and the middle of them otherwise. A real bill is in whole kWh.
//   - Nothing below atLeast is looked at, as the household used what the sub-meter did at least.
//
// The result's difference is the bill minus what the consumption costs, and it's 0 when there is an exact match.
func (t ElectricityTariff) HouseholdFromBill(bill int64, days int, atLeast int64) (int64, HouseholdSource, error) {
	cost := func(wh int64) (ElectricityCalculation, error) { return t.householdBill(wh, days) }

	least, err := cost(atLeast)
	if err != nil {
		return 0, HouseholdSource{}, err
	}
	if bill < least.Total {
		if atLeast == 0 {
			return 0, HouseholdSource{}, ElectricityError{"household_bill", fmt.Sprintf(
				"The bill is below the fixed fees, which come to %s on every bill.", dirhams(least.Total))}
		}

		return 0, HouseholdSource{}, ElectricityError{"household_bill", fmt.Sprintf(
			"The bill is below %s, which the %s of the sub-meter alone cost on a bill.", dirhams(least.Total), kilowattHours(atLeast))}
	}

	most, err := cost(MaxElectricityIndex)
	if err != nil {
		return 0, HouseholdSource{}, err
	}
	if bill > most.Total {
		return 0, HouseholdSource{}, ElectricityError{"household_bill", "The bill is more than any consumption comes to."}
	}

	// totals fails for a tariff that can't be calculated, which was checked with the first call.
	totals := func(wh int64) int64 {
		c, _ := cost(wh)

		return c.Total
	}
	// first is the smallest consumption in a range that costs at least an amount.
	first := func(amount int64) int64 {
		return atLeast + int64(sort.Search(int(MaxElectricityIndex-atLeast+1), func(i int) bool {
			return totals(atLeast+int64(i)) >= amount
		}))
	}

	found := first(bill)
	if found > atLeast && totals(found) != bill && bill-totals(found-1) <= totals(found)-bill {
		found--
	}
	computed := totals(found)

	// The plateau is every consumption that costs the same.
	low, high := first(computed), first(computed+1)-1
	chosen := pickRound(low, high)

	energy, _ := cost(chosen)
	source := HouseholdSource{
		Bill:       bill,
		Computed:   computed,
		Difference: bill - computed,
		Exact:      bill == computed,
		TPPAN:      energy.TPPAN.Household,
		Fees:       energy.Fixed.HouseholdHT,
		VAT:        energy.VAT,
	}
	for _, line := range energy.Energy {
		source.Energy += line.HT
	}

	return chosen, source, nil
}

// pickRound takes the roundest value from low to high, and the one nearest their middle among those.
func pickRound(low, high int64) int64 {
	middle := (low + high) / 2
	for _, step := range []int64{1000, 100, 10} {
		var best int64 = -1
		for _, wh := range []int64{middle / step * step, (middle/step + 1) * step} {
			if wh >= low && wh <= high && (best < 0 || abs(wh-middle) < abs(best-middle)) {
				best = wh
			}
		}
		if best >= 0 {
			return best
		}
	}

	return middle
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}

	return n
}

func dirhams(cents int64) string {
	return fmt.Sprintf("%d.%02d DH", cents/100, cents%100)
}

func kilowattHours(wh int64) string {
	return fmt.Sprintf("%d.%03d kWh", wh/1000, wh%1000)
}
