package models

import (
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/search"
)

// Electricity counts in Wh, which are thousandths of a kWh, so meter indexes like 84.705 kWh stay exact. Rates are in
// millionths of a dirham per kWh, and amounts in cents.

// ElectricitySetting has the sub-meter that is billed every month, and the tariff its receipts are calculated with.
type ElectricitySetting struct {
	ID     int64 `json:"-"`
	UserID int64 `json:"-"`
	// AccountName is who gets the receipts.
	AccountName string  `json:"account_name"`
	MeterNumber *string `json:"meter_number"`
	// StartingIndex is the previous index of the first month only, in Wh.
	StartingIndex int64                      `json:"starting_index"`
	Tariff        db.JSON[ElectricityTariff] `json:"tariff"`
	CreatedAt     time.Time                  `json:"-"`
	UpdatedAt     time.Time                  `json:"-"`

	User *User `json:"-" model:"belongs_to"`
}

// DefaultElectricitySetting is what an account starts with, before its settings are saved.
func DefaultElectricitySetting() ElectricitySetting {
	return ElectricitySetting{AccountName: "Sayda", Tariff: db.NewJSON(DefaultElectricityTariff())}
}

// ElectricityTariff is the domestic grid of the distributor.
type ElectricityTariff struct {
	Version string `json:"version"`
	// DayBasis is the number of days that the thresholds are for. Periods of other lengths prorate them.
	DayBasis int `json:"day_basis"`
	// VATRate is in hundredths of a percent, like 2000 for 20%.
	VATRate      int64 `json:"vat_rate"`
	TPPANEnabled bool  `json:"tppan_enabled"`
	// TPPANExemptUpTo is in Wh. A household above it pays the TPPAN on all of its consumption.
	TPPANExemptUpTo int64 `json:"tppan_exempt_up_to"`
	// TPPANShare is the part of the household's TPPAN on the receipt, in hundredths of a percent.
	TPPANShare int64 `json:"tppan_share"`
	// FeeShare is the part of the fixed fees on the receipt, in hundredths of a percent.
	FeeShare   int64                `json:"fee_share"`
	Tranches   []ElectricityTranche `json:"tranches"`
	TPPANBands []TPPANBand          `json:"tppan_bands"`
	FixedFees  []ElectricityFee     `json:"fixed_fees"`
}

type ElectricityTranche struct {
	Label string `json:"label"`
	// UpTo is in Wh, and the last tranche has none.
	UpTo *int64 `json:"up_to"`
	// Rate is without VAT.
	Rate int64 `json:"rate"`
	// Selective prices all of the consumption at its rate once the household reaches it, while the tranches below it
	// are progressive and price every part at the rate of its own tranche.
	Selective bool `json:"selective"`
}

type TPPANBand struct {
	// Width is in Wh, and only the last band may have none.
	Width *int64 `json:"width"`
	Rate  int64  `json:"rate"`
}

type ElectricityFee struct {
	Label string `json:"label"`
	// Amount is without VAT.
	Amount int64 `json:"amount"`
}

// ElectricityExtra is added to the receipt as it is, without VAT.
type ElectricityExtra struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
}

// MaxElectricityIndex keeps every product of the calculation exact in JavaScript too.
const MaxElectricityIndex = 100_000_000_000

const maxElectricityRate = 100_000_000

// DefaultElectricityTariff is the 2026 domestic tariff that the console of the owner uses.
func DefaultElectricityTariff() ElectricityTariff {
	kWh := func(amount int64) *int64 { return new(amount * 1000) }

	return ElectricityTariff{
		Version:         "2026-usage-domestique",
		DayBasis:        30,
		VATRate:         2000,
		TPPANEnabled:    true,
		TPPANExemptUpTo: 200_000,
		TPPANShare:      5000,
		FeeShare:        5000,
		Tranches: []ElectricityTranche{
			{Label: "Tranche 1", UpTo: kWh(100), Rate: 750_800},
			{Label: "Tranche 2", UpTo: kWh(150), Rate: 894_300},
			{Label: "Tranche 3", UpTo: kWh(210), Rate: 894_300},
			{Label: "Tranche 4", UpTo: kWh(310), Rate: 973_000, Selective: true},
			{Label: "Tranche 5", UpTo: kWh(510), Rate: 1_151_400, Selective: true},
			{Label: "Tranche 6", Rate: 1_329_800, Selective: true},
		},
		TPPANBands: []TPPANBand{
			{Width: kWh(100), Rate: 100_000},
			{Width: kWh(100), Rate: 150_000},
			{Rate: 200_000},
		},
		FixedFees: []ElectricityFee{
			{Label: "Entretien compteur", Amount: 715},
			{Label: "Location compteur", Amount: 639},
			{Label: "Entretien branchement", Amount: 438},
		},
	}
}

func (t *ElectricityTariff) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.Version, rule.Max(80)),
		rule.Field(&t.DayBasis, rule.Between(1, 366)).Label("day basis"),
		rule.Field(&t.VATRate, rule.Between(0, 10000)).Label("VAT"),
		rule.Field(&t.TPPANExemptUpTo, rule.Between(0, MaxElectricityIndex)).Label("exemption"),
		rule.Field(&t.TPPANShare, rule.Between(0, 10000)).Label("TPPAN share"),
		rule.Field(&t.FeeShare, rule.Between(0, 10000)).Label("fixed fees share"),
		rule.Field(&t.Tranches, rule.Required, rule.Max(12)),
		rule.Field(&t.TPPANBands, rule.Required, rule.Max(8)).Label("TPPAN bands"),
		rule.Field(&t.FixedFees, rule.Present, rule.Max(12)).Label("fixed fees"),
	)
}

func (t *ElectricityTranche) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.Label, rule.Required, rule.Max(80)),
		rule.Field(&t.UpTo, rule.Between(1, MaxElectricityIndex)).Label("limit"),
		rule.Field(&t.Rate, rule.Between(0, maxElectricityRate)),
	)
}

func (b *TPPANBand) Rules() validation.Rules {
	return validation.For(b,
		rule.Field(&b.Width, rule.Between(1, MaxElectricityIndex)),
		rule.Field(&b.Rate, rule.Between(0, maxElectricityRate)),
	)
}

func (f *ElectricityFee) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(120)),
		rule.Field(&f.Amount, rule.Between(0, MaxPrice)),
	)
}

func (e *ElectricityExtra) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.Label, rule.Required, rule.Max(120)),
		rule.Field(&e.Amount, rule.Between(0, MaxPrice)),
	)
}

// Problems are what the field rules can't see: the tranches and bands have to follow each other.
func (t ElectricityTariff) Problems() validation.Errors {
	var problems validation.Errors

	var limit int64
	selective := false
	for i, tranche := range t.Tranches {
		field := fmt.Sprintf("tariff.tranches.%d", i)
		last := i == len(t.Tranches)-1

		switch {
		case last && tranche.UpTo != nil:
			problems.Add(field+".up_to", "The last tranche has no limit.")
		case !last && tranche.UpTo == nil:
			problems.Add(field+".up_to", "Only the last tranche may have no limit.")
		case tranche.UpTo != nil && *tranche.UpTo <= limit:
			problems.Add(field+".up_to", "Each limit is above the one before it.")
		}
		if tranche.UpTo != nil {
			limit = *tranche.UpTo
		}

		if selective && !tranche.Selective {
			problems.Add(field+".selective", "Progressive tranches come before the selective ones.")
		}
		selective = selective || tranche.Selective
	}

	for i, band := range t.TPPANBands {
		if band.Width == nil && i < len(t.TPPANBands)-1 {
			problems.Add(fmt.Sprintf("tariff.tppan_bands.%d.width", i), "Only the last band may have no width.")
		}
	}

	return problems
}

type ElectricityStatus string

const (
	DraftElectricity     ElectricityStatus = "draft"
	ConfirmedElectricity ElectricityStatus = "confirmed"
)

// ElectricityStatement is the receipt of a month for the sub-meter. It isn't an invoice of the distributor: the
// household's consumption only chooses the tranche and the TPPAN, and the sub-meter's own consumption is what's billed.
type ElectricityStatement struct {
	ID     int64 `json:"id"`
	UserID int64 `json:"-"`
	// Reference is the time that the receipt was made, like 20261205164512. It stays the same for good.
	Reference   string            `json:"reference"`
	Year        int               `json:"year"`
	Month       int               `json:"month"`
	Status      ElectricityStatus `json:"status"`
	AccountName string            `json:"account_name"`
	MeterNumber *string           `json:"meter_number"`
	// The indexes and the household are in Wh.
	PreviousIndex int64 `json:"previous_index"`
	CurrentIndex  int64 `json:"current_index"`
	Household     int64 `json:"household"`
	// HouseholdMode is "kwh" when the household's consumption was typed in, and "bill" when it was worked out from
	// HouseholdBill, the total with VAT of the household's bill in cents.
	HouseholdMode  string                      `json:"household_mode"`
	HouseholdBill  *int64                      `json:"household_bill"`
	PreviousReadOn date.Date                   `json:"previous_read_on"`
	ReadOn         date.Date                   `json:"read_on"`
	Extras         db.JSON[[]ElectricityExtra] `json:"extras"`
	Notes          *string                     `json:"notes"`
	// Total is in cents, and is what the receipt asks for.
	Total int64 `json:"total"`
	// Calculation keeps the tariff it was made with, so changing the settings later doesn't change it.
	Calculation db.JSON[ElectricityCalculation] `json:"calculation"`
	PaidOn      *date.Date                      `json:"paid_on"`
	ConfirmedAt *time.Time                      `json:"confirmed_at"`
	CreatedAt   time.Time                       `json:"created_at"`
	UpdatedAt   time.Time                       `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

func (s ElectricityStatement) IsConfirmed() bool {
	return s.Status == ConfirmedElectricity
}

// Before tells whether the statement is for an earlier month than another one.
func (s ElectricityStatement) Before(year, month int) bool {
	return s.Year < year || s.Year == year && s.Month < month
}

// UnmarshalJSON fills in a missing fee share with half, which is what later receipts use. A share that's written as 0 stays 0.
func (t *ElectricityTariff) UnmarshalJSON(data []byte) error {
	type tariff ElectricityTariff
	var raw tariff
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*t = ElectricityTariff(raw)

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	if _, ok := keys["fee_share"]; !ok {
		t.FeeShare = 5000
	}

	return nil
}

// electricityZone is where the owner is, so a receipt's reference reads like the clock on the wall.
const electricityZone = "Africa/Casablanca"

// ElectricityLocation is the time zone that the references are written in.
func ElectricityLocation() (*time.Location, error) {
	return time.LoadLocation(electricityZone)
}

// ElectricityReference writes a moment as yyyyMMddHHmmss, in the time zone of the owner.
func ElectricityReference(at time.Time) string {
	return at.Format("20060102150405")
}

// SearchEntries finds a receipt by its reference or its month.
func (s ElectricityStatement) SearchEntries() []search.Entry {
	return []search.Entry{{
		Label:    s.Reference,
		Detail:   time.Date(s.Year, time.Month(s.Month), 1, 0, 0, 0, 0, time.UTC).Format("January 2006"),
		Keywords: []string{s.AccountName},
		URL:      fmt.Sprintf("/electricity/%d", s.ID),
	}}
}
