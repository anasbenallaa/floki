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

func SelfEmployed(_ *factory.Faker, organization *models.Organization) {
	organization.Type = models.SelfEmployed
}
