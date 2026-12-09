package services

import (
	"context"
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/uptimekuma"
	"app/wasla"
)

type Services struct {
	// WebAuthn is built on first use, so a bad APP_URL breaks only passkeys.
	WebAuthn func() (*webauthn.WebAuthn, error)
	SeedUser SeedUser
	// SeedFile has the data of the seeders, except for the user, and its path starts at the root of the application.
	SeedFile string
	// ConsoleSeedDir, when it is set and the directory is there, is where the console seeders read the exports of the
	// old Console app from, and is like SeedFile, unless it's an absolute path. When it isn't, they read the files
	// that are in the application.
	ConsoleSeedDir string
	UptimeKuma     *uptimekuma.Client
	// Wasla is the internal WhatsApp connector, which only the private network of the server reaches.
	Wasla *wasla.Client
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
		ConsoleSeedDir: env.String("CONSOLE_SEED_DIR", ""),
		UptimeKuma: uptimekuma.NewClient(
			env.String("UPTIME_KUMA_URL", ""),
			env.String("UPTIME_KUMA_API_KEY", ""),
		),
		Wasla: newWasla(env),
	}
}

func newWasla(env *config.Env) *wasla.Client {
	client := wasla.New(env.String("WASLA_URL", wasla.DefaultURL), env.String("WASLA_SECRET", ""))
	client.Limits = wasla.LimitsFromEnv(func(name string) string { return env.String(name, "") })

	return client
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
