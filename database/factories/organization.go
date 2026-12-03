package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Organization = factory.New(func(fake *factory.Faker) models.Organization {
	return models.Organization{
		Type: models.LLC,
		Name: new(fake.Company()),
	}
})
