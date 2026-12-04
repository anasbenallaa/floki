package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Loan = factory.New(func(fake *factory.Faker) models.Loan {
	return models.Loan{
		Type:   models.Lent,
		Name:   fake.Name(),
		Amount: 100000,
		Date:   date.Date{Year: 2026, Month: time.March, Day: 10},
	}
})
