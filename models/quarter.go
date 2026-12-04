package models

import (
	"time"

	"go.laravel.com/date"
)

// The rules for services of self-employed people in Morocco, with amounts in cents of a dirham.
const (
	// RevenueLimit is for a year. Those who are above it two years in a row can't stay self-employed.
	RevenueLimit = 200_000_00
	// ClientLimit is for a year too. Clients in Morocco withhold a tax of 30% from what they pay above it.
	ClientLimit = 80_000_00

	declarationFee      = 10_00
	highestContribution = 3_600_00
)

// contributions are what CNSS gets for a quarter, by the highest tax that each of them is for. Above the last one, it's
// the highest contribution.
var contributions = []struct{ maxTax, amount int64 }{
	{125_00, 300_00},
	{250_00, 390_00},
	{625_00, 570_00},
	{1_250_00, 720_00},
	{2_500_00, 1_050_00},
	{6_250_00, 1_500_00},
	{12_500_00, 2_250_00},
}

// Quarter is three months of self-employed income, with what has to be paid for them in Morocco.
type Quarter struct {
	Number  int   `json:"number"`
	Revenue int64 `json:"revenue"`
	Tax     int64 `json:"tax"`
	CNSS    int64 `json:"cnss"`
	Fee     int64 `json:"fee"`
	// Due is the tax, the CNSS and the fee together, and Profit is what they leave of the revenue.
	Due      int64     `json:"due"`
	Profit   int64     `json:"profit"`
	StartsOn date.Date `json:"starts_on"`
	EndsOn   date.Date `json:"ends_on"`
	// DueOn is the last day to declare and pay.
	DueOn       date.Date    `json:"due_on"`
	Declaration *Declaration `json:"declaration"`
}

// NewQuarter has nothing to pay without revenue.
func NewQuarter(year, number int, revenue int64) Quarter {
	start := date.Date{Year: year, Month: time.Month(number*3 - 2), Day: 1}
	quarter := Quarter{
		Number:   number,
		Revenue:  revenue,
		StartsOn: start,
		EndsOn:   start.AddMonths(3).AddDays(-1),
		DueOn:    start.AddMonths(4).AddDays(-1),
	}

	if revenue > 0 {
		quarter.Tax = TaxOn(revenue)
		quarter.CNSS = contributionFor(quarter.Tax)
		quarter.Fee = declarationFee
	}

	quarter.Due = quarter.Tax + quarter.CNSS + quarter.Fee
	quarter.Profit = revenue - quarter.Due

	return quarter
}

// QuarterOf returns the number of the quarter that a day is in.
func QuarterOf(day date.Date) int {
	return (int(day.Month) + 2) / 3
}

// TaxOn returns 1% of the revenue, rounded to a cent.
func TaxOn(revenue int64) int64 {
	return (revenue + 50) / 100
}

func contributionFor(tax int64) int64 {
	for _, contribution := range contributions {
		if tax <= contribution.maxTax {
			return contribution.amount
		}
	}

	return highestContribution
}
