package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Invoice = factory.New(func(fake *factory.Faker) models.Invoice {
	return models.Invoice{
		ClientName: new(fake.Company()),
		Number:     "2026001",
		IssuedOn:   date.Date{Year: 2026, Month: time.March, Day: 10},
		Lines:      db.NewJSON([]models.InvoiceLine{{Description: "Website", Quantity: 1, Price: 100000}}),
	}
})
