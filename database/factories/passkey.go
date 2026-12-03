package factories

import (
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var Passkey = factory.New(func(fake *factory.Faker) models.Passkey {
	id := []byte(fake.UUID())

	return models.Passkey{
		Name:         fake.Word(),
		CredentialID: id,
		Credential:   crypt.NewEncrypted(webauthn.Credential{ID: id}),
	}
})
