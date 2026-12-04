package factories

import (
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Login = factory.New(func(fake *factory.Faker) models.Login {
	return models.Login{
		Websites: db.JSON[[]string]{V: []string{fake.Slug() + ".com"}},
		Username: new(fake.Email()),
		Password: crypt.NewEncrypted(fake.UUID()),
	}
})
