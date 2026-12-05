package services

import (
	"context"
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/uptimekuma"
)

type Services struct {
	// WebAuthn is built on first use, so a bad APP_URL breaks only passkeys.
	WebAuthn func() (*webauthn.WebAuthn, error)
	SeedUser SeedUser
	// SeedFile has the data of the seeders, except for the user, and its path starts at the root of the application.
	SeedFile string
	// ConsoleSeedDir has the exports of the old Console app that the console seeders read, and is like SeedFile, unless
	// it's an absolute path.
	ConsoleSeedDir string
	UptimeKuma     *uptimekuma.Client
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
		SeedFile:       env.String("SEED_FILE", "database/seeders/data.json"),
		ConsoleSeedDir: env.String("CONSOLE_SEED_DIR", "database/seeders/console"),
		UptimeKuma: uptimekuma.NewClient(
			env.String("UPTIME_KUMA_URL", ""),
			env.String("UPTIME_KUMA_API_KEY", ""),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
