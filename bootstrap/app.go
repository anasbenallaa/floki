package bootstrap

import (
	"net"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support"
)

// The sidebar component writes this cookie from JavaScript, so it can't be encrypted...
const sidebarCookie = "sidebar_state"

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.EncryptCookies{Except: []string{sidebarCookie}})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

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
		"name":        config.From(r).App.Name,
		"status":      r.Session().Get("status"),
		"auth.user":   models.CurrentUser(r),
		"sidebarOpen": sidebarOpen(r),
	}, nil
}

func sidebarOpen(r *web.Request) bool {
	cookie, err := r.Cookie(sidebarCookie)

	return err != nil || cookie.Value == "true"
}
