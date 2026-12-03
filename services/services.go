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
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		WebAuthn: sync.OnceValues(func() (*webauthn.WebAuthn, error) {
			return newWebAuthn(app.Config().App)
		}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
