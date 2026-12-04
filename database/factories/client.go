package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Client = factory.New(func(fake *factory.Faker) models.Client {
	return models.Client{
		Type:        models.Company,
		Status:      models.ActiveClient,
		Name:        fake.Company(),
		Country:     "MA",
		Identifiers: db.JSON[map[string]string]{V: map[string]string{}},
	}
})
