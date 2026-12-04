package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var LoanPayment = factory.New(func(fake *factory.Faker) models.LoanPayment {
	return models.LoanPayment{
		Amount: 10000,
		Date:   date.Date{Year: 2026, Month: time.April, Day: 5},
	}
})
