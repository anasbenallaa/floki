package services

import (
	"context"
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// WebAuthn is built on first use, so a bad APP_URL breaks only passkeys.
	WebAuthn func() (*webauthn.WebAuthn, error)
	SeedUser SeedUser
}

// SeedUser is the account that the users seeder creates.
type SeedUser struct {
	Name     string
	Email    string
	Password string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		WebAuthn: sync.OnceValues(func() (*webauthn.WebAuthn, error) {
			return newWebAuthn(app.Config().App)
		}),
		SeedUser: SeedUser{
			Name:     env.String("SEED_USER_NAME", "Admin"),
			Email:    env.String("SEED_USER_EMAIL", ""),
			Password: env.String("SEED_USER_PASSWORD", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
