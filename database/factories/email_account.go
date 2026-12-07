package factories

import (
	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var EmailAccount = factory.New(func(fake *factory.Faker) models.EmailAccount {
	return models.EmailAccount{
		Name:       fake.Company(),
		Provider:   models.SMTP,
		Host:       new("smtp." + fake.Slug() + ".com"),
		Port:       new(587),
		Encryption: new(models.StartTLS),
		Username:   new(crypt.NewEncrypted(fake.Email())),
		Password:   new(crypt.NewEncrypted(fake.UUID())),
	}
})
