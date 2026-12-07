package factories

import (
	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var CloudflareToken = factory.New(func(fake *factory.Faker) models.CloudflareToken {
	return models.CloudflareToken{
		Name:    fake.Company(),
		Token:   crypt.NewEncrypted(fake.UUID()),
		TokenID: fake.UUID(),
	}
})
