package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var InvoiceDesign = factory.New(func(fake *factory.Faker) models.InvoiceDesign {
	return models.InvoiceDesign{
		Name: fake.Word(),
		Layout: db.NewJSON(models.InvoiceLayout{
			Body: []models.InvoiceBlock{{ID: "items", Type: "items"}},
		}),
	}
})
