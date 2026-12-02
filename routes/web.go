package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/verification"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("register"))

		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/forgot-password", passwordresets.Create).Name("password.request")
		route.Post("/forgot-password", passwordresets.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-email"))
		route.Get("/reset-password/{token}", passwordresets.Edit).Name("password.reset")
		route.Post("/reset-password", passwordresets.Update).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Show).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Update).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Redirect("/settings", "/settings/profile")
		route.Get("/settings/profile", profile.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profile.Update)
		route.Delete("/settings/profile", profile.Destroy)
		route.Get("/settings/password", passwords.Edit).Name("password.edit")
		route.Put("/settings/password", passwords.Update).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
		route.Inertia("/settings/appearance", "settings/Appearance").Name("appearance.edit").
			WithHead(head.Head{Title: "Appearance settings"})
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
