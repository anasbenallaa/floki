package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Alert = factory.New(func(fake *factory.Faker) models.Alert {
	return models.Alert{
		Category:    "Security",
		Title:       fake.Sentence(),
		Description: fake.Sentence(),
		URL:         "/settings/password",
	}
})
