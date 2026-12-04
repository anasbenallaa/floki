package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Income = factory.New(func(fake *factory.Faker) models.Income {
	return models.Income{
		ClientName: new(fake.Company()),
		Amount:     100000,
		ReceivedOn: date.Date{Year: 2026, Month: time.March, Day: 10},
	}
})
