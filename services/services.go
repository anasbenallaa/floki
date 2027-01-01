package services

import (
	"cmp"
	"context"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	laravel "go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/config"

	"app/deepseek"
	"app/models"
	"app/sshterminal"
	"app/stripe"
	"app/uptimekuma"
	"app/whatsapp"
	"app/wise"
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
	// Wise reads the statements of the Wise account, and WiseSyncFrom is the first day that it may add, if set.
	Wise         *wise.Client
	WiseSyncFrom string
	// Stripe verifies Stripe webhooks and reads balance transactions with a restricted read-only key.
	Stripe *stripe.Client
	// WhatsApp is Floki's embedded whatsmeow engine, limits and outbound pacing settings.
	WhatsApp *whatsapp.Engine
	// MCP is who may use the MCP server, which is closed without a token.
	MCP MCP
	// Assistant is the AI provider of the app, which is nil without its key.
	Assistant *ai.ProviderTarget
	// DeepSeek is the assistant's DeepSeek provider from the environment, which is nil without its key.
	DeepSeek *deepseek.Provider
	// SSHTickets issues short-lived single-use tickets for SSH terminal WebSockets.
	SSHTickets *sshterminal.TicketStore
	// SSHConfig configures timeouts for browser SSH terminal sessions.
	SSHConfig sshterminal.Config
	// AppURL is the configured application origin URL.
	AppURL string
}

type MCP struct {
	Token string
	// UserEmail is whose books the token opens. It can stay empty while the app has only one user.
	UserEmail string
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
		Wise: wise.NewClient(
			env.String("WISE_API_URL", ""),
			env.String("WISE_API_TOKEN", ""),
			int64(env.Int("WISE_PROFILE_ID", 0)),
		),
		WiseSyncFrom: env.String("WISE_SYNC_FROM", ""),
		Stripe: stripe.NewClient(
			env.String("STRIPE_API_URL", ""),
			env.String("STRIPE_API_KEY", ""),
			env.String("STRIPE_WEBHOOK_SECRET", ""),
		),
		WhatsApp:   newWhatsApp(env),
		MCP:        MCP{Token: env.String("MCP_TOKEN", ""), UserEmail: env.String("MCP_USER_EMAIL", "")},
		Assistant:  newAssistant(env),
		DeepSeek:   deepseekFromEnv(env),
		SSHTickets: sshterminal.NewTicketStore(sshterminal.DefaultTicketTTL),
		SSHConfig:  sshterminal.Config{},
		AppURL:     app.Config().App.URL,
	}
}

func deepseekFromEnv(env *config.Env) *deepseek.Provider {
	key := env.String("DEEPSEEK_API_KEY", "")
	if key == "" {
		return nil
	}

	return &deepseek.Provider{
		BaseURL: cmp.Or(env.String("DEEPSEEK_BASE_URL", ""), "https://api.deepseek.com"),
		APIKey:  key,
		Model:   cmp.Or(env.String("DEEPSEEK_MODEL", ""), "deepseek-flash"),
	}
}

// newAssistant is DeepSeek, which speaks the protocol of OpenAI.
func newAssistant(env *config.Env) *ai.ProviderTarget {
	key := env.String("DEEPSEEK_API_KEY", "")
	if key == "" {
		return nil
	}

	target := ai.Custom(deepseek.Provider{
		BaseURL: cmp.Or(env.String("DEEPSEEK_BASE_URL", ""), "https://api.deepseek.com"),
		APIKey:  key,
		Model:   cmp.Or(env.String("DEEPSEEK_MODEL", ""), "deepseek-flash"),
	})

	return &target
}

func newWhatsApp(env *config.Env) *whatsapp.Engine {
	limits := whatsapp.LimitsFromEnv(func(name string) string { return env.String(name, "") })
	minInterval := env.Int("WA_MIN_INTERVAL_SECONDS", models.DefaultMinIntervalSeconds)
	if minInterval < 0 {
		minInterval = models.DefaultMinIntervalSeconds
	}
	manager := whatsapp.NewManager(whatsapp.Config{
		Limits:             limits,
		MinIntervalSeconds: minInterval,
		Jitter:             2 * time.Second,
		ProxyURL:           env.String("WA_PROXY_URL", ""),
		LogLevel:           env.String("WA_LOG_LEVEL", "WARN"),
	})

	return &whatsapp.Engine{
		Gateway:            manager,
		Limits:             limits,
		MinIntervalSeconds: minInterval,
		Jitter:             2 * time.Second,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
