package bootstrap

import (
	"context"
	"net"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/mobileauth"
	"app/jobs"
	"app/listeners"
	"app/mcpservers"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// In production, the proxy that handles HTTPS reaches the app over a private Docker network...
			m.Proxies = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

			m.Global.Remove(middleware.HandleCORS{})
			m.Global.Prepend(mobileauth.CORS{}, mobileauth.Transport{
				RequireHTTPS: cfg.App.Env != config.Local && cfg.App.Env != config.Testing,
			})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Errors: web.Errors{
			// Notes and secrets in the vault are encrypted, so the session shouldn't keep a readable copy...
			DontFlash: []string{"notes", "access_key_id", "secret_access_key", "api_key", "access_client_id", "access_client_secret", "openai_api_key"},
		},
		Views: resources.Views,
		Head: head.Config{
			Defaults: head.Head{
				ThemeColors: []head.ThemeColor{{Color: "#0a0a0a"}},
				Icons:       []head.Icon{head.AppleTouchIcon("/apple-touch-icon.png", "180x180")},
				Manifest:    "/manifest.json",
			},
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Ticks:     commands.Ticks,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		Packages: []laravel.Package{mcpservers.Package()},

		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", support.SMTP{Address: net.JoinHostPort(
				app.Env().String("MAIL_HOST", "127.0.0.1"),
				app.Env().String("MAIL_PORT", "1025"),
			)})

			return nil
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":         config.From(r).App.Name,
		"status":       r.Session().Get("status"),
		"auth.user":    models.CurrentUser(r),
		"unreadAlerts": inertia.Lazy(countUnreadAlerts),
	}, nil
}

func countUnreadAlerts(ctx context.Context) (int, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return 0, nil
	}

	return model.Related[models.Alert](user, "alerts").WhereNull("read_at").Count(ctx)
}
