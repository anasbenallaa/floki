package factories

import (
	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var StorageKey = factory.New(func(fake *factory.Faker) models.StorageKey {
	return models.StorageKey{
		Name:            fake.Company(),
		Endpoint:        new("https://" + fake.Slug() + ".r2.cloudflarestorage.com"),
		Bucket:          new(fake.Slug()),
		AccessKeyID:     crypt.NewEncrypted(fake.UUID()),
		SecretAccessKey: crypt.NewEncrypted(fake.UUID()),
	}
})
