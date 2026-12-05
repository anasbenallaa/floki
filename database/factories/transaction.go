package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// Transaction is money that a client paid into an account, which it needs to be given.
var Transaction = factory.New(func(fake *factory.Faker) models.Transaction {
	return models.Transaction{
		Type:         models.MoneyIn,
		Date:         date.Date{Year: 2026, Month: time.March, Day: 10},
		Amount:       100000,
		Currency:     "USD",
		USDRate:      1,
		MADRate:      10,
		Category:     new(models.ClientRevenue),
		Counterparty: new(fake.Company()),
	}
})
