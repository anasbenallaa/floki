package routes

import (
	"os"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apiwhatsappchatreads"
	"app/handlers/apiwhatsappmessagemedia"
	"app/handlers/apiwhatsappmessages"
	"app/whatsapp"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	mobile(route)

	// A file comes in the body, as base64 JSON or multipart, and uploads to WhatsApp before the response.
	limits := whatsapp.LimitsFromEnv(os.Getenv)
	route.Post("/whatsapp/messages", apiwhatsappmessages.Store).
		Limits(web.Limits{Body: limits.RequestBytes(), Uploads: limits.UploadBytes()}).
		Timeout(6 * time.Minute).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("whatsapp-api"))
	route.Post("/whatsapp/chats/{jid}/read", apiwhatsappchatreads.Store).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("whatsapp-api"))
	route.Get("/whatsapp/messages/{message}/media", apiwhatsappmessagemedia.Show).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("whatsapp-api"))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
