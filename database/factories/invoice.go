package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Invoice = factory.New(func(fake *factory.Faker) models.Invoice {
	return models.Invoice{Number: "2026001"}
})
