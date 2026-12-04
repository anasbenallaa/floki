// Package exchangerates reads the rates that the European Central Bank publishes on every working day.
package exchangerates

import (
	"context"
	"encoding/xml"
	"errors"
	"time"

	"go.laravel.com/httpclient"
)

const url = "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-daily.xml"

// InDollars returns what one unit of every currency is worth in US dollars.
func InDollars(ctx context.Context) (map[string]float64, error) {
	res, err := httpclient.Timeout(5*time.Second).Get(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, err
	}

	// The bank has what one euro is worth in every other currency...
	var published struct {
		Rates []struct {
			Currency string  `xml:"currency,attr"`
			Rate     float64 `xml:"rate,attr"`
		} `xml:"Cube>Cube>Cube"`
	}
	if err := xml.Unmarshal([]byte(res.Text()), &published); err != nil {
		return nil, err
	}

	perEuro := map[string]float64{"EUR": 1}
	for _, rate := range published.Rates {
		if rate.Rate > 0 {
			perEuro[rate.Currency] = rate.Rate
		}
	}
	if perEuro["USD"] == 0 {
		return nil, errors.New("exchangerates: the dollar is missing from the rates")
	}

	inDollars := make(map[string]float64, len(perEuro))
	for currency, rate := range perEuro {
		inDollars[currency] = perEuro["USD"] / rate
	}

	return inDollars, nil
}
