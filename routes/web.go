package routes

import (
	"net/http"
	"os"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/aisettings"
	"app/handlers/alerts"
	"app/handlers/assistant"
	"app/handlers/assistantconfirmations"
	"app/handlers/assistantconversations"
	"app/handlers/assistantmessages"
	"app/handlers/assistantproposals"
	"app/handlers/assistanttranscriptions"
	"app/handlers/avatars"
	"app/handlers/bucketfilecontents"
	"app/handlers/bucketfiles"
	"app/handlers/bucketfolders"
	"app/handlers/bucketmetrics"
	"app/handlers/buckets"
	"app/handlers/clients"
	"app/handlers/clientstatuses"
	"app/handlers/cloudflaretokenconnections"
	"app/handlers/cloudflaretokens"
	"app/handlers/dashboard"
	"app/handlers/dashboardcards"
	"app/handlers/declarationpapers"
	"app/handlers/declarations"
	"app/handlers/defaultinvoicedesigns"
	"app/handlers/documents"
	"app/handlers/electricity"
	"app/handlers/electricityconfirmations"
	"app/handlers/electricitypayments"
	"app/handlers/electricitypreviews"
	"app/handlers/electricitysettings"
	"app/handlers/emailaccountconnections"
	"app/handlers/emailaccounts"
	"app/handlers/expenses"
	"app/handlers/filings"
	"app/handlers/incomereceipts"
	"app/handlers/incomes"
	"app/handlers/invoiceconfirmations"
	"app/handlers/invoicedesigns"
	"app/handlers/invoiceexports"
	"app/handlers/invoiceimages"
	"app/handlers/invoices"
	"app/handlers/llc"
	"app/handlers/loanpayments"
	"app/handlers/loans"
	"app/handlers/lockedmonths"
	"app/handlers/logins"
	"app/handlers/mcpkeys"
	"app/handlers/monitors"
	"app/handlers/organizationfiles"
	"app/handlers/passkeylogins"
	"app/handlers/passkeys"
	"app/handlers/passkeyunlocks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/personalexpenses"
	"app/handlers/profile"
	"app/handlers/readalerts"
	"app/handlers/remotemcpservers"
	"app/handlers/searchresults"
	"app/handlers/selfemployed"
	"app/handlers/serverhostkeys"
	"app/handlers/servers"
	"app/handlers/serverterminals"
	"app/handlers/serverterminaltickets"
	"app/handlers/sessions"
	"app/handlers/storagekeyconnections"
	"app/handlers/storagekeys"
	"app/handlers/stripewebhooks"
	"app/handlers/transactions"
	"app/handlers/unreadalerts"
	"app/handlers/vaultunlocks"
	"app/handlers/verification"
	"app/handlers/whatsappapikeys"
	"app/handlers/whatsappclients"
	"app/handlers/whatsappdiagnostics"
	"app/handlers/whatsappnumbers"
	"app/handlers/whatsapppairings"
	"app/handlers/whatsappsend"
	"app/handlers/wisesyncs"
	"app/whatsapp"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/login")
	mobileSettings(route)
	route.Get("/internal/invoice-exports/{export}", invoiceexports.Print)
	route.Post("/internal/invoice-exports/{export}/file", invoiceexports.StoreFile).
		Without(middleware.ValidateCSRFToken{}).
		Limits(web.Limits{Body: 200 << 20})

	route.Post("/webhooks/stripe", stripewebhooks.Store).
		Without(middleware.ValidateCSRFToken{})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Post("/login/passkey/options", passkeylogins.Create).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("passkey-login-options"))
		route.Post("/login/passkey", passkeylogins.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("passkey-login"))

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

		route.Get("/alerts", alerts.Index).Name("alerts.index")
		route.Patch("/alerts/{alert}", alerts.Update).Name("alerts.update")
		route.Post("/alerts/read", readalerts.Store)
		route.Get("/alerts/unread", unreadalerts.Index)

		route.Redirect("/settings", "/settings/profile")
		route.Get("/settings/profile", profile.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profile.Update)
		route.Post("/settings/avatar", avatars.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("avatar-upload"))
		route.Delete("/settings/avatar", avatars.Destroy)
		// Every upload gets a new name, so browsers may keep a photo for good...
		route.Get("/avatars/{avatar}", avatars.Show).
			Middleware(middleware.CacheHeaders{Private: true, MaxAge: 365 * 24 * time.Hour, Immutable: true})
		route.Get("/settings/password", passwords.Edit).Name("password.edit")
		route.Put("/settings/password", passwords.Update).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Put("/dashboard/cards", dashboardcards.Update)
		route.Delete("/dashboard/cards", dashboardcards.Destroy)
		route.Get("/search", searchresults.Index)

		route.Get("/assistant", assistant.Show)
		route.Post("/assistant/messages", assistantmessages.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("assistant-messages"))
		route.Post("/assistant/messages/stream", assistantmessages.Stream).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("assistant-messages"))
		route.Post("/assistant/proposals/{proposal}/confirmation", assistantconfirmations.Store)
		route.Delete("/assistant/proposals/{proposal}", assistantproposals.Destroy)
		route.Post("/assistant/transcriptions", assistanttranscriptions.Store).
			Limits(web.Limits{Uploads: 26 << 20}).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("assistant-voice"))
		route.Get("/assistant/activity", assistant.Activity)
		route.Get("/assistant/whatsapp/{number}", assistant.Pairing)
		route.Patch("/assistant/conversations/{conversation}", assistantconversations.Update)
		route.Delete("/assistant/conversations/{conversation}", assistantconversations.Destroy)
		route.Get("/ai", assistant.Page)

		route.Get("/clients", clients.Index).Name("clients.index")
		route.Get("/clients/create", clients.Create)
		route.Post("/clients", clients.Store)
		route.Get("/clients/{client}", clients.Edit).Name("clients.edit")
		route.Patch("/clients/{client}", clients.Update)
		route.Delete("/clients/{client}", clients.Destroy)
		route.Patch("/clients/statuses", clientstatuses.Update)

		route.Get("/income", incomes.Index).Name("income.index")
		route.Post("/income", incomes.Store)
		route.Patch("/income/{income}", incomes.Update)
		route.Delete("/income/{income}", incomes.Destroy)
		route.Put("/income/{income}/receipt", incomereceipts.Update)
		route.Get("/income/{organization}", incomes.Redirect)
		route.Post("/income/self-employed/{year}/invoice-export", invoiceexports.Store)
		route.Get("/income/invoice-exports/{export}", invoiceexports.Download)
		route.Get("/income/{organization}/{year}", incomes.Show).Name("income.show")
		route.Put("/income/declarations/{year}/{quarter}", declarations.Update).
			Limits(web.Limits{Uploads: 25 << 20}).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("document-upload"))
		route.Get("/income/declarations/{year}/{quarter}/{paper}", declarationpapers.Show).
			Name("declaration-papers.show")
		route.Delete("/income/declarations/{year}/{quarter}", declarations.Destroy)
		route.Post("/income/llc/transactions", transactions.Store)
		route.Patch("/income/llc/transactions/{transaction}", transactions.Update)
		route.Delete("/income/llc/transactions/{transaction}", transactions.Destroy)
		route.Post("/income/llc/wise-sync", wisesyncs.Store).
			Middleware(middleware.ThrottlePerMinute(4).WithBucket("wise-sync"))
		route.Put("/income/llc/locked-months/{year}/{month}", lockedmonths.Update)
		route.Delete("/income/llc/locked-months/{year}/{month}", lockedmonths.Destroy)
		route.Put("/income/llc/filings/{deadline}/{year}", filings.Update)
		route.Delete("/income/llc/filings/{deadline}/{year}", filings.Destroy)

		route.Get("/invoices", invoices.Index).Name("invoices.index")
		route.Get("/invoices/create", invoices.Create)
		route.Post("/invoices", invoices.Store)
		route.Get("/invoices/{invoice}", invoices.Edit).Name("invoices.edit")
		route.Patch("/invoices/{invoice}", invoices.Update)
		route.Delete("/invoices/{invoice}", invoices.Destroy)
		route.Post("/invoices/{invoice}/confirmation", invoiceconfirmations.Store)

		route.Get("/expenses", expenses.Index).Name("expenses.index")
		route.Get("/expenses/personal", personalexpenses.Index).Name("expenses.personal.index")
		route.Get("/expenses/personal/{year}/{month}", personalexpenses.Show).Name("expenses.personal.show")
		route.Post("/expenses/personal", personalexpenses.Store)
		route.Patch("/expenses/personal/{expense}", personalexpenses.Update)
		route.Delete("/expenses/personal/{expense}", personalexpenses.Destroy)
		route.Get("/expenses/{organization}/{year}", expenses.Edit).Name("expenses.edit")
		route.Put("/expenses/{organization}/{year}", expenses.Update)

		route.Get("/loans", loans.Index).Name("loans.index")
		route.Post("/loans", loans.Store)
		route.Get("/loans/{loan}", loans.Edit).Name("loans.edit")
		route.Patch("/loans/{loan}", loans.Update)
		route.Delete("/loans/{loan}", loans.Destroy)
		route.Post("/loans/{loan}/payments", loanpayments.Store)
		route.Delete("/loans/{loan}/payments/{payment}", loanpayments.Destroy)

		route.Get("/electricity", electricity.Index).Name("electricity.index")
		route.Get("/electricity/create", electricity.Create)
		route.Post("/electricity", electricity.Store)
		route.Post("/electricity/preview", electricitypreviews.Store)
		route.Get("/electricity/{statement}", electricity.Edit).Name("electricity.edit")
		route.Patch("/electricity/{statement}", electricity.Update)
		route.Delete("/electricity/{statement}", electricity.Destroy)
		route.Post("/electricity/{statement}/confirmation", electricityconfirmations.Store)
		route.Delete("/electricity/{statement}/confirmation", electricityconfirmations.Destroy)
		route.Put("/electricity/{statement}/payment", electricitypayments.Update)
		route.Delete("/electricity/{statement}/payment", electricitypayments.Destroy)

		route.Get("/uptime/{type?}", monitors.Index).Name("monitors.index")
		route.Get("/uptime/{type}/{monitor}", monitors.Show).Name("monitors.show")

		route.Get("/buckets", buckets.Index).Name("buckets.index")
		route.Get("/buckets/{storage}/{bucket}", buckets.Show).Name("buckets.show")
		route.Get("/buckets/{storage}/{bucket}/metrics", bucketmetrics.Show)
		// Opens a file with a link that has to stay out of the browser's cache...
		route.Get("/buckets/{storage}/{bucket}/files", bucketfiles.Show).
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Post("/buckets/{storage}/{bucket}/files", bucketfiles.Store).
			Limits(web.Limits{Uploads: 512 << 20}).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("bucket-upload"))
		route.Delete("/buckets/{storage}/{bucket}/files", bucketfiles.Destroy)
		route.Get("/buckets/{storage}/{bucket}/files/contents", bucketfilecontents.Show).
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Post("/buckets/{storage}/{bucket}/folders", bucketfolders.Store)
		route.Delete("/buckets/{storage}/{bucket}/folders", bucketfolders.Destroy)

		// The Chats page is gone: WhatsApp opens on Numbers, and old chat links go there too...
		route.Redirect("/whatsapp", "/whatsapp/clients")
		route.Redirect("/whatsapp/chats", "/whatsapp/clients")
		route.Redirect("/whatsapp/chats/{path...}", "/whatsapp/clients")
		route.Get("/whatsapp/clients", whatsappclients.Index).Name("whatsapp-clients.index")
		route.Post("/whatsapp/clients", whatsappclients.Store)
		route.Patch("/whatsapp/clients/{client}", whatsappclients.Update)
		route.Delete("/whatsapp/clients/{client}", whatsappclients.Destroy)
		route.Post("/whatsapp/clients/{client}/numbers", whatsappnumbers.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("whatsapp-numbers"))
		// The page holds a QR code that links the number, which browsers shouldn't keep on disk...
		route.Get("/whatsapp/numbers/{number}", whatsappnumbers.Show).Name("whatsapp-numbers.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Patch("/whatsapp/numbers/{number}", whatsappnumbers.Update)
		route.Delete("/whatsapp/numbers/{number}", whatsappnumbers.Destroy)
		route.Post("/whatsapp/numbers/{number}/pairing", whatsapppairings.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("whatsapp-numbers"))
		route.Delete("/whatsapp/numbers/{number}/pairing", whatsapppairings.Destroy)
		route.Get("/whatsapp/diagnostics", whatsappdiagnostics.Show).Name("whatsapp-diagnostics.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Get("/whatsapp/send", whatsappsend.Index).Name("whatsapp-send.index").
			Middleware(middleware.CacheHeaders{NoStore: true})
		// A document can be up to 100 MB, like through the API...
		limits := whatsapp.LimitsFromEnv(os.Getenv)
		route.Post("/whatsapp/send", whatsappsend.Store).
			Limits(web.Limits{Body: limits.RequestBytes(), Uploads: limits.UploadBytes()}).
			Middleware(middleware.ThrottlePerMinute(60).WithBucket("whatsapp-send"))
		route.Get("/whatsapp/api-keys", whatsappapikeys.Index).Name("whatsapp-api-keys.index")
		route.Post("/whatsapp/api-keys", whatsappapikeys.Store)
		route.Delete("/whatsapp/api-keys/{key}", whatsappapikeys.Destroy)

		route.Get("/vault", logins.Index).Name("vault.index")
		route.Post("/vault/unlock", vaultunlocks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("vault-unlock"))
		route.Post("/vault/unlock/passkey/options", passkeyunlocks.Create).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("passkey-unlock-options"))
		route.Post("/vault/unlock/passkey", passkeyunlocks.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("passkey-unlock"))
		route.Post("/vault/logins", logins.Store)
		// The page holds a password, which browsers shouldn't keep on disk...
		route.Get("/vault/logins/{login}", logins.Show).Name("logins.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Patch("/vault/logins/{login}", logins.Update)
		route.Delete("/vault/logins/{login}", logins.Destroy)
		route.Get("/vault/storage-keys", storagekeys.Index).Name("storage-keys.index")
		route.Post("/vault/storage-keys", storagekeys.Store)
		route.Post("/vault/storage-keys/connection", storagekeyconnections.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("storage-key-connection"))
		// The page holds a secret, which browsers shouldn't keep on disk either...
		route.Get("/vault/storage-keys/{key}", storagekeys.Show).Name("storage-keys.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Patch("/vault/storage-keys/{key}", storagekeys.Update)
		route.Delete("/vault/storage-keys/{key}", storagekeys.Destroy)
		route.Get("/vault/email-accounts", emailaccounts.Index).Name("email-accounts.index")
		route.Post("/vault/email-accounts", emailaccounts.Store)
		route.Post("/vault/email-accounts/connection", emailaccountconnections.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("email-account-connection"))
		// The page holds a password or an API key, which browsers shouldn't keep on disk either...
		route.Get("/vault/email-accounts/{account}", emailaccounts.Show).Name("email-accounts.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Patch("/vault/email-accounts/{account}", emailaccounts.Update)
		route.Delete("/vault/email-accounts/{account}", emailaccounts.Destroy)
		route.Get("/vault/cloudflare-tokens", cloudflaretokens.Index).Name("cloudflare-tokens.index")
		route.Post("/vault/cloudflare-tokens", cloudflaretokens.Store)
		route.Post("/vault/cloudflare-tokens/connection", cloudflaretokenconnections.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("cloudflare-token-connection"))
		// The page holds the token, which browsers shouldn't keep on disk either...
		route.Get("/vault/cloudflare-tokens/{token}", cloudflaretokens.Show).Name("cloudflare-tokens.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Patch("/vault/cloudflare-tokens/{token}", cloudflaretokens.Update)
		route.Delete("/vault/cloudflare-tokens/{token}", cloudflaretokens.Destroy)
		route.Get("/vault/servers", servers.Index).Name("servers.index")
		route.Post("/vault/servers", servers.Store)
		route.Get("/vault/servers/{server}", servers.Show).Name("servers.show").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Patch("/vault/servers/{server}", servers.Update)
		route.Delete("/vault/servers/{server}", servers.Destroy)
		route.Delete("/vault/servers/{server}/host-key", serverhostkeys.Destroy)
		route.Get("/vault/servers/{server}/terminal", serverterminals.Show).Name("servers.terminal").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Post("/vault/servers/{server}/terminal/ticket", serverterminaltickets.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("ssh-terminal-connect"))
		route.Get("/vault/servers/{server}/terminal/ws", serverterminals.Connect).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("ssh-terminal-connect"))

		route.Get("/settings/passkeys", passkeys.Index).Name("passkeys.index")
		route.Post("/settings/passkeys/options", passkeys.Create).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("passkey-options"))
		route.Post("/settings/passkeys", passkeys.Store)
		route.Delete("/settings/passkeys/{passkey}", passkeys.Destroy).Name("passkeys.destroy").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("passkey-removal"))

		// The page shows a new key once, which browsers shouldn't keep on disk...
		route.Get("/settings/ai", aisettings.Edit).Name("ai-settings.edit")
		route.Patch("/settings/ai", aisettings.Update)
		route.Post("/settings/ai/test", aisettings.Test).Middleware(middleware.ThrottlePerMinute(10).WithBucket("ai-test"))
		route.Get("/settings/mcp", mcpkeys.Index).Name("mcp-keys.index").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Post("/settings/mcp", mcpkeys.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("mcp-key"))
		route.Delete("/settings/mcp/{key}", mcpkeys.Destroy)
		route.Get("/settings/mcp-servers", remotemcpservers.Index).Name("mcp-servers.index").
			Middleware(middleware.CacheHeaders{NoStore: true})
		route.Post("/settings/mcp-servers", remotemcpservers.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("mcp-server-save"))
		route.Patch("/settings/mcp-servers/{server}", remotemcpservers.Update)
		route.Delete("/settings/mcp-servers/{server}", remotemcpservers.Destroy)
		route.Post("/settings/mcp-servers/{server}/test", remotemcpservers.Test).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("mcp-server-test"))

		route.Get("/settings/self-employed", selfemployed.Edit).Name("self-employed.edit")
		route.Patch("/settings/self-employed", selfemployed.Update).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("organization-update"))
		route.Get("/settings/llc", llc.Edit).Name("llc.edit")
		route.Patch("/settings/llc", llc.Update).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("organization-update"))
		route.Post("/settings/{organization}/documents", documents.Store).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("document-upload"))
		route.Get("/settings/{organization}/documents/{document}", documents.Show).Name("documents.show")
		route.Delete("/settings/{organization}/documents/{document}", documents.Destroy)
		route.Post("/settings/llc/accounts", accounts.Store)
		route.Patch("/settings/llc/accounts/{account}", accounts.Update)
		route.Delete("/settings/llc/accounts/{account}", accounts.Destroy)
		route.Get("/settings/electricity", electricitysettings.Edit).Name("electricity-settings.edit")
		route.Patch("/settings/electricity", electricitysettings.Update)
		route.Get("/settings/invoices", invoicedesigns.Index).Name("invoice-designs.index")
		route.Get("/settings/invoices/create", invoicedesigns.Create)
		route.Post("/settings/invoices", invoicedesigns.Store)
		route.Get("/settings/invoices/{design}", invoicedesigns.Edit).Name("invoice-designs.edit")
		route.Patch("/settings/invoices/{design}", invoicedesigns.Update)
		route.Delete("/settings/invoices/{design}", invoicedesigns.Destroy)
		route.Post("/settings/invoices/{design}/default", defaultinvoicedesigns.Store)
		route.Post("/settings/invoices/{design}/images", invoiceimages.Store).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("invoice-image-upload"))
		// Like photos, a new logo or signature gets a new name...
		route.Get("/organizations/{organization}/{file}", organizationfiles.Show).
			Middleware(middleware.CacheHeaders{Private: true, MaxAge: 365 * 24 * time.Hour, Immutable: true})
		route.Get("/organizations/{organization}/invoices/{image}", invoiceimages.Show).
			Middleware(middleware.CacheHeaders{Private: true, MaxAge: 365 * 24 * time.Hour, Immutable: true})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
