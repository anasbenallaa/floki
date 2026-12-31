package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":   "testing",
			"APP_DEBUG": "true",
			// Tests never reach an AI provider or open the MCP server with what .env has...
			"DEEPSEEK_API_KEY":     "",
			"MCP_TOKEN":            "",
			"MCP_USER_EMAIL":       "",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"FILESYSTEM_DISK":      "local",
			// Tests use local files unless they fake an S3 bucket themselves...
			"AWS_ACCESS_KEY_ID":     "",
			"AWS_SECRET_ACCESS_KEY": "",
			"AWS_BUCKET":            "",
			"INERTIA_SSR":           "false",
			"MAIL_MAILER":           "log",
			"OTEL_SDK_DISABLED":     "true",
			"QUEUE_CONNECTION":      "sync",
			"SEARCH_ENGINE":         "database",
			"SESSION_DRIVER":        "memory",
			"SMS_SENDER":            "log",
			// The tests that need Uptime Kuma fake their own, instead of the one that .env may point to...
			"STRIPE_API_KEY":        "",
			"STRIPE_API_URL":        "",
			"STRIPE_WEBHOOK_SECRET": "",
			"UPTIME_KUMA_API_KEY":   "",
			"UPTIME_KUMA_URL":       "",
			"WORKFLOW_STORE":        "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
