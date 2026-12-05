package models

import (
	"math/big"

	"go.laravel.com/date"
)

// ElectricityReading is what a month is calculated from.
type ElectricityReading struct {
	PreviousIndex int64
	CurrentIndex  int64
	Household     int64
	// HouseholdBill is the total with VAT of the household's bill in cents, which the household's consumption is
	// worked out from instead of Household when it's set.
	HouseholdBill  *int64
	PreviousReadOn date.Date
	ReadOn         date.Date
	Extras         []ElectricityExtra
}

// ElectricityCalculation is the receipt of a month, line by line. Quantities are in Wh and amounts in cents.
type ElectricityCalculation struct {
	Days        int   `json:"days"`
	Consumption int64 `json:"consumption"`
	Household   int64 `json:"household"`
	// HouseholdSource is there when the household's consumption was worked out from the total of its bill.
	HouseholdSource *HouseholdSource `json:"household_source"`
	// Tranche is the one that the household reached, counting from 1.
	Tranche      int               `json:"tranche"`
	TrancheLabel string            `json:"tranche_label"`
	Selective    bool              `json:"selective"`
	Energy       []ElectricityLine `json:"energy"`
	Fees         []ElectricityLine `json:"fees"`
	// Fixed is the household's fees and the share of them on the receipt.
	Fixed  FeeCharge          `json:"fixed"`
	TPPAN  TPPANCharge        `json:"tppan"`
	Extras []ElectricityExtra `json:"extras"`
	// HT also has the TPPAN, which has no VAT, like the console does.
	HT     int64             `json:"ht"`
	VAT    int64             `json:"vat"`
	TTC    int64             `json:"ttc"`
	Total  int64             `json:"total"`
	Tariff ElectricityTariff `json:"tariff"`
}

// ElectricityLine has no quantity or rate when it's a fixed fee.
type ElectricityLine struct {
	Label    string `json:"label"`
	Quantity int64  `json:"quantity"`
	Rate     int64  `json:"rate"`
	HT       int64  `json:"ht"`
	VAT      int64  `json:"vat"`
	TTC      int64  `json:"ttc"`
}

// FeeCharge is the household's fixed fees and the share of them on the receipt. Energy stays in full.
type FeeCharge struct {
	Share        int64 `json:"share"`
	HouseholdHT  int64 `json:"household_ht"`
	HouseholdVAT int64 `json:"household_vat"`
	Household    int64 `json:"household"`
	// Amount is the TTC of the share, which has the odd cent.
	Amount int64 `json:"amount"`
}

type TPPANCharge struct {
	Enabled bool        `json:"enabled"`
	Exempt  bool        `json:"exempt"`
	Bands   []TPPANLine `json:"bands"`
	// Household is the TPPAN of the whole household, of which the receipt has its share.
	Household int64 `json:"household"`
	Share     int64 `json:"share"`
	Amount    int64 `json:"amount"`
}

type TPPANLine struct {
	Quantity int64 `json:"quantity"`
	Rate     int64 `json:"rate"`
	Amount   int64 `json:"amount"`
}

// ElectricityError is a reading that can't be calculated, for one of its fields.
type ElectricityError struct {
	Field   string
	Message string
}

func (e ElectricityError) Error() string {
	return e.Message
}

var (
	tenMillion  = big.NewRat(10_000_000, 1)
	tenThousand = big.NewRat(10_000, 1)
	errNoTariff = ElectricityError{"tariff", "Fix the tranches and TPPAN bands in the electricity settings first."}
)

// Calculate works with exact fractions, and rounds every line to the cent, half away from zero.
func (t ElectricityTariff) Calculate(reading ElectricityReading) (ElectricityCalculation, error) {
	if len(t.Tranches) == 0 || len(t.TPPANBands) == 0 || t.DayBasis < 1 || len(t.Problems()) > 0 {
		return ElectricityCalculation{}, errNoTariff
	}

	days := reading.PreviousReadOn.DaysUntil(reading.ReadOn)
	consumption := reading.CurrentIndex - reading.PreviousIndex

	switch {
	case days < 1:
		return ElectricityCalculation{}, ElectricityError{"read_on", "Read the meter after the previous reading."}
	case days > 366:
		return ElectricityCalculation{}, ElectricityError{"read_on", "A month can't be longer than a year."}
	case consumption < 0:
		return ElectricityCalculation{}, ElectricityError{"current_index", "The index can't be below the previous one."}
	case reading.HouseholdBill == nil && reading.Household < consumption:
		return ElectricityCalculation{}, ElectricityError{"household", "The household used at least what the sub-meter did."}
	}

	var source *HouseholdSource
	if reading.HouseholdBill != nil {
		household, found, err := t.HouseholdFromBill(*reading.HouseholdBill, days, consumption)
		if err != nil {
			return ElectricityCalculation{}, err
		}
		reading.Household, source = household, &found
	}

	prorate := func(wh int64) *big.Rat {
		return new(big.Rat).SetFrac(big.NewInt(wh*int64(days)), big.NewInt(int64(t.DayBasis)))
	}
	household := big.NewRat(reading.Household, 1)

	reached := len(t.Tranches) - 1
	for i, tranche := range t.Tranches {
		if tranche.UpTo != nil && household.Cmp(prorate(*tranche.UpTo)) <= 0 {
			reached = i
			break
		}
	}

	c := ElectricityCalculation{
		Days:            days,
		Consumption:     consumption,
		Household:       reading.Household,
		HouseholdSource: source,
		Tranche:         reached + 1,
		TrancheLabel:    t.Tranches[reached].Label,
		Selective:       t.Tranches[reached].Selective,
		Energy:          []ElectricityLine{},
		Fees:            []ElectricityLine{},
		Extras:          append([]ElectricityExtra{}, reading.Extras...),
		Tariff:          t,
	}

	own := big.NewRat(consumption, 1)
	if consumption > 0 && c.Selective {
		c.Energy = append(c.Energy, t.line(t.Tranches[reached].Label, own, t.Tranches[reached].Rate))
	} else if consumption > 0 {
		// Every progressive tranche up to the reached one has its part, which ends at its prorated limit...
		start := new(big.Rat)
		for i := 0; i <= reached && start.Cmp(own) < 0; i++ {
			end := own
			if i < reached {
				end = minRat(own, prorate(*t.Tranches[i].UpTo))
			}
			quantity := new(big.Rat).Sub(end, start)
			if quantity.Sign() > 0 {
				c.Energy = append(c.Energy, t.line(t.Tranches[i].Label, quantity, t.Tranches[i].Rate))
			}
			start = end
		}
	}

	// Each fee is calculated in full, then the receipt takes its share of that fee's already rounded HT and VAT,
	// so the odd cent of a half stays on the receipt. For the 2026 fees, that comes to 10.77 DH TTC of 21.51.
	c.Fixed.Share = t.FeeShare
	for _, fee := range t.FixedFees {
		ht, vat := fee.Amount, t.vatOf(fee.Amount)
		c.Fixed.HouseholdHT += ht
		c.Fixed.HouseholdVAT += vat
		herHT, herVAT := t.shareOf(ht), t.shareOf(vat)
		c.Fees = append(c.Fees, ElectricityLine{Label: fee.Label, HT: herHT, VAT: herVAT, TTC: herHT + herVAT})
	}
	c.Fixed.Household = c.Fixed.HouseholdHT + c.Fixed.HouseholdVAT
	for _, fee := range c.Fees {
		c.Fixed.Amount += fee.TTC
	}

	c.TPPAN = t.tppan(household, prorate)

	for _, line := range append(append([]ElectricityLine{}, c.Energy...), c.Fees...) {
		c.HT += line.HT
		c.VAT += line.VAT
	}
	c.HT += c.TPPAN.Amount
	c.TTC = c.HT + c.VAT
	c.Total = c.TTC
	for _, extra := range c.Extras {
		c.Total += extra.Amount
	}

	return c, nil
}

func (t ElectricityTariff) line(label string, quantity *big.Rat, rate int64) ElectricityLine {
	ht := round(cents(quantity, rate))
	vat := t.vatOf(ht)

	return ElectricityLine{Label: label, Quantity: round(quantity), Rate: rate, HT: ht, VAT: vat, TTC: ht + vat}
}

func (t ElectricityTariff) vatOf(ht int64) int64 {
	return round(new(big.Rat).Quo(big.NewRat(ht*t.VATRate, 1), tenThousand))
}

// shareOf is the part of an already rounded amount that goes on the receipt. An odd cent stays there.
func (t ElectricityTariff) shareOf(amount int64) int64 {
	return round(new(big.Rat).Quo(big.NewRat(amount*t.FeeShare, 1), tenThousand))
}

// tppan is a gate, not a deduction: a household above the exemption pays it on everything from the first kWh.
func (t ElectricityTariff) tppan(household *big.Rat, prorate func(int64) *big.Rat) TPPANCharge {
	charge := TPPANCharge{Enabled: t.TPPANEnabled, Bands: []TPPANLine{}}
	if !t.TPPANEnabled || household.Cmp(prorate(t.TPPANExemptUpTo)) <= 0 {
		charge.Exempt = t.TPPANEnabled
		return charge
	}

	total := new(big.Rat)
	start := new(big.Rat)
	for i, band := range t.TPPANBands {
		if start.Cmp(household) >= 0 {
			break
		}
		end := household
		if band.Width != nil && i < len(t.TPPANBands)-1 {
			end = minRat(household, new(big.Rat).Add(start, prorate(*band.Width)))
		}
		quantity := new(big.Rat).Sub(end, start)
		amount := cents(quantity, band.Rate)
		total.Add(total, amount)
		charge.Bands = append(charge.Bands, TPPANLine{Quantity: round(quantity), Rate: band.Rate, Amount: round(amount)})
		start = end
	}

	charge.Household = round(total)

	// The bands are rounded one by one, so the last one takes what makes them add up to the total...
	var shown int64
	for _, band := range charge.Bands {
		shown += band.Amount
	}
	if n := len(charge.Bands); n > 0 {
		charge.Bands[n-1].Amount += charge.Household - shown
	}

	charge.Share = t.TPPANShare
	// An odd cent stays on the receipt...
	charge.Amount = round(new(big.Rat).Quo(big.NewRat(charge.Household*t.TPPANShare, 1), tenThousand))

	return charge
}

// cents is what a quantity in Wh costs at a rate in millionths of a dirham per kWh.
func cents(quantity *big.Rat, rate int64) *big.Rat {
	amount := new(big.Rat).Mul(quantity, big.NewRat(rate, 1))

	return amount.Quo(amount, tenMillion)
}

// round rounds half away from zero, for amounts that are never below zero.
func round(value *big.Rat) int64 {
	doubled := new(big.Int).Mul(value.Num(), big.NewInt(2))
	doubled.Add(doubled, value.Denom())
	denominator := new(big.Int).Mul(value.Denom(), big.NewInt(2))

	return doubled.Div(doubled, denominator).Int64()
}

func minRat(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) <= 0 {
		return a
	}

	return b
}
