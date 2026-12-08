package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/waslawebhooks"
)

// Webhooks are posted by other services, which sign them instead of having a session.
func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/wasla", waslawebhooks.Store).
		Middleware(middleware.ThrottlePerMinute(1200).WithBucket("wasla-webhooks"))
}
