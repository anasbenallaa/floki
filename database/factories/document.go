package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Document = factory.New(func(fake *factory.Faker) models.Document {
	return models.Document{
		Type:  models.EINLetter,
		Title: fake.Sentence(),
		Path:  "organizations/documents/letter.pdf",
	}
})
