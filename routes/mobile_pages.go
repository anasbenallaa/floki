package routes

import (
	"os"
	"time"

	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/assistant"
	"app/handlers/assistantconfirmations"
	"app/handlers/assistantmessages"
	"app/handlers/assistantproposals"
	"app/handlers/assistanttranscriptions"
	"app/handlers/avatars"
	"app/handlers/bucketfilecontents"
	"app/handlers/bucketfiles"
	"app/handlers/bucketfolders"
	"app/handlers/buckets"
	"app/handlers/clients"
	"app/handlers/clientstatuses"
	"app/handlers/cloudflaretokenconnections"
	"app/handlers/cloudflaretokens"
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
	"app/handlers/invoiceimages"
	"app/handlers/invoices"
	"app/handlers/llc"
	"app/handlers/loanpayments"
	"app/handlers/loans"
	"app/handlers/lockedmonths"
	"app/handlers/logins"
	"app/handlers/mcpkeys"
	"app/handlers/mobileauth"
	"app/handlers/mobilebridge"
	"app/handlers/mobiledevices"
	"app/handlers/monitors"
	"app/handlers/organizationfiles"
	"app/handlers/passkeys"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/selfemployed"
	"app/handlers/storagekeyconnections"
	"app/handlers/storagekeys"
	"app/handlers/transactions"
	"app/handlers/whatsappapikeys"
	"app/handlers/whatsappclients"
	"app/handlers/whatsappdiagnostics"
	"app/handlers/whatsappnumbers"
	"app/handlers/whatsapppairings"
	"app/handlers/whatsappsend"
	"app/handlers/wisesyncs"
	"app/whatsapp"
)

var (
	loginVault      = mobilebridge.Vault{Prop: "login", What: "login", Secrets: []string{"password", "notes"}}
	storageVault    = mobilebridge.Vault{Prop: "storageKey", What: "storage key", Secrets: []string{"access_key_id", "secret_access_key", "notes"}}
	emailVault      = mobilebridge.Vault{Prop: "emailAccount", What: "email account", Secrets: []string{"username", "password", "api_key", "notes"}}
	cloudflareVault = mobilebridge.Vault{Prop: "cloudflareToken", What: "cloudflare token", Secrets: []string{"token", "notes"}}
)

// mobilePages serves the rest of the web app through its own handlers.
func mobilePages(route *routing.Router) {
	page := mobilebridge.Page
	limits := whatsapp.LimitsFromEnv(os.Getenv)

	route.Get("/assistant", assistant.Show)
	route.Post("/assistant/messages", assistantmessages.Store).Timeout(3 * time.Minute).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("assistant-messages"))
	// The same server-sent events as the web chat, so the app can show the answer as it is written.
	route.Post("/assistant/messages/stream", assistantmessages.Stream).Timeout(3 * time.Minute).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("assistant-messages"))
	route.Post("/assistant/proposals/{proposal}/confirmation", assistantconfirmations.Store)
	route.Delete("/assistant/proposals/{proposal}", assistantproposals.Destroy)
	route.Post("/assistant/transcriptions", assistanttranscriptions.Store).Timeout(3 * time.Minute).
		Limits(web.Limits{Uploads: 26 << 20}).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("assistant-voice"))

	route.Get("/elevation", mobileauth.ElevationStatus)
	route.Post("/elevation", mobileauth.ElevateDevice)
	route.Delete("/elevation", mobileauth.EndElevation)
	route.Delete("/clients/{client}", page(clients.Destroy))
	route.Patch("/clients/statuses", page(clientstatuses.Update))
	route.Get("/income/{organization}/{year}/details", page(incomes.Show))
	route.Post("/income", page(incomes.Store))
	route.Patch("/income/{income}", page(incomes.Update))
	route.Delete("/income/{income}", page(incomes.Destroy))
	route.Put("/income/{income}/receipt", page(incomereceipts.Update))
	route.Put("/income/declarations/{year}/{quarter}", page(declarations.Update)).Limits(web.Limits{Uploads: 25 << 20}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("document-upload"))
	route.Get("/income/declarations/{year}/{quarter}/{paper}", page(declarationpapers.Show))
	route.Delete("/income/declarations/{year}/{quarter}", page(declarations.Destroy))
	route.Post("/income/llc/transactions", page(transactions.Store))
	route.Patch("/income/llc/transactions/{transaction}", page(transactions.Update))
	route.Delete("/income/llc/transactions/{transaction}", page(transactions.Destroy))
	route.Post("/income/llc/wise-sync", page(wisesyncs.Store)).Middleware(middleware.ThrottlePerMinute(4).WithBucket("wise-sync"))
	route.Put("/income/llc/locked-months/{year}/{month}", page(lockedmonths.Update))
	route.Delete("/income/llc/locked-months/{year}/{month}", page(lockedmonths.Destroy))
	route.Put("/income/llc/filings/{deadline}/{year}", page(filings.Update))
	route.Delete("/income/llc/filings/{deadline}/{year}", page(filings.Destroy))
	route.Get("/invoice-form", page(invoices.Create))
	route.Post("/invoices", page(invoices.Store))
	route.Get("/invoices/{invoice}/details", page(invoices.Edit))
	route.Patch("/invoices/{invoice}", page(invoices.Update))
	route.Delete("/invoices/{invoice}", page(invoices.Destroy))
	route.Post("/invoices/{invoice}/confirmation", page(invoiceconfirmations.Store))
	route.Put("/expenses/{organization}/{year}/lines/{line}", expenses.MobileUpdate)
	route.Delete("/expenses/{organization}/{year}/lines/{line}", expenses.MobileDestroy)
	route.Get("/loans", page(loans.Index))
	route.Post("/loans", page(loans.Store))
	route.Get("/loans/{loan}", page(loans.Edit))
	route.Patch("/loans/{loan}", page(loans.Update))
	route.Delete("/loans/{loan}", page(loans.Destroy))
	route.Post("/loans/{loan}/payments", page(loanpayments.Store))
	route.Delete("/loans/{loan}/payments/{payment}", page(loanpayments.Destroy))
	route.Get("/electricity", page(electricity.Index))
	route.Get("/electricity/create", page(electricity.Create))
	route.Post("/electricity", page(electricity.Store))
	route.Post("/electricity/preview", page(electricitypreviews.Store))
	route.Get("/electricity/{statement}", page(electricity.Edit))
	route.Patch("/electricity/{statement}", page(electricity.Update))
	route.Delete("/electricity/{statement}", page(electricity.Destroy))
	route.Post("/electricity/{statement}/confirmation", page(electricityconfirmations.Store))
	route.Delete("/electricity/{statement}/confirmation", page(electricityconfirmations.Destroy))
	route.Put("/electricity/{statement}/payment", page(electricitypayments.Update))
	route.Delete("/electricity/{statement}/payment", page(electricitypayments.Destroy))
	route.Get("/uptime/{type?}", page(monitors.Index))
	route.Get("/uptime/{type}/{monitor}", page(monitors.Show))
	route.Get("/whatsapp/clients", page(whatsappclients.Index))
	route.Post("/whatsapp/clients", page(whatsappclients.Store))
	route.Patch("/whatsapp/clients/{client}", page(whatsappclients.Update))
	route.Delete("/whatsapp/clients/{client}", page(whatsappclients.Destroy))
	route.Post("/whatsapp/clients/{client}/numbers", page(whatsappnumbers.Store)).Middleware(middleware.ThrottlePerMinute(20).WithBucket("whatsapp-numbers"))
	route.Get("/whatsapp/numbers/{number}", page(whatsappnumbers.Show))
	route.Patch("/whatsapp/numbers/{number}", page(whatsappnumbers.Update))
	route.Delete("/whatsapp/numbers/{number}", page(whatsappnumbers.Destroy))
	route.Post("/whatsapp/numbers/{number}/pairing", page(whatsapppairings.Store)).Middleware(middleware.ThrottlePerMinute(20).WithBucket("whatsapp-numbers"))
	route.Delete("/whatsapp/numbers/{number}/pairing", page(whatsapppairings.Destroy))
	route.Get("/whatsapp/diagnostics", page(whatsappdiagnostics.Show))
	route.Get("/whatsapp/send", page(whatsappsend.Index))
	route.Post("/whatsapp/send", page(whatsappsend.Store)).Limits(web.Limits{Body: limits.RequestBytes(), Uploads: limits.UploadBytes()}).Timeout(6 * time.Minute).Middleware(middleware.ThrottlePerMinute(60).WithBucket("whatsapp-send"))
	route.Get("/whatsapp/api-keys", page(whatsappapikeys.Index))
	route.Delete("/whatsapp/api-keys/{key}", page(whatsappapikeys.Destroy))
	route.Get("/settings/profile", mobilebridge.With(profile.Edit, mobilebridge.Options{Shape: mobilebridge.Profile}))
	route.Patch("/settings/profile", page(profile.Update)).Middleware(mobileauth.PasswordCheck{Field: "current_password"})
	route.Get("/settings/avatar", avatars.MobileShow)
	route.Post("/settings/avatar", page(avatars.Store)).Limits(web.Limits{Uploads: 4 << 20}).Middleware(middleware.ThrottlePerMinute(10).WithBucket("avatar-upload"))
	route.Delete("/settings/avatar", page(avatars.Destroy))
	route.Put("/settings/password", page(mobileauth.WithSessionGuard(passwords.Update))).Middleware(mobileauth.PasswordCheck{Field: "current_password"})
	route.Get("/settings/passkeys", page(passkeys.Index))
	route.Delete("/settings/passkeys/{passkey}", page(passkeys.Destroy)).Middleware(mobileauth.PasswordCheck{Field: "password"})
	route.Get("/settings/devices", page(mobiledevices.Index))
	route.Delete("/settings/devices/{device}", page(mobiledevices.Destroy))
	route.Delete("/settings/devices/requests/{login}", page(mobiledevices.Deny))
	route.Get("/settings/mcp", page(mcpkeys.Index))
	route.Delete("/settings/mcp/{key}", page(mcpkeys.Destroy))
	route.Get("/settings/self-employed", page(selfemployed.Edit))
	route.Patch("/settings/self-employed", page(selfemployed.Update)).Limits(web.Limits{Uploads: 8 << 20}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("organization-update"))
	route.Get("/settings/llc", page(llc.Edit))
	route.Patch("/settings/llc", page(llc.Update)).Limits(web.Limits{Uploads: 8 << 20}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("organization-update"))
	route.Post("/settings/{organization}/documents", page(documents.Store)).Limits(web.Limits{Uploads: 12 << 20}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("document-upload"))
	route.Get("/settings/{organization}/documents/{document}", page(documents.Show))
	route.Delete("/settings/{organization}/documents/{document}", page(documents.Destroy))
	route.Post("/settings/llc/accounts", page(accounts.Store))
	route.Patch("/settings/llc/accounts/{account}", page(accounts.Update))
	route.Delete("/settings/llc/accounts/{account}", page(accounts.Destroy))
	route.Get("/settings/electricity", page(electricitysettings.Edit))
	route.Patch("/settings/electricity", page(electricitysettings.Update))
	route.Get("/settings/invoices", page(invoicedesigns.Index))
	route.Post("/settings/invoices", page(invoicedesigns.Store)).Limits(web.Limits{Body: 512 << 10})
	route.Get("/settings/invoices/{design}", page(invoicedesigns.Edit))
	route.Patch("/settings/invoices/{design}", page(invoicedesigns.Update)).Limits(web.Limits{Body: 512 << 10})
	route.Delete("/settings/invoices/{design}", page(invoicedesigns.Destroy))
	route.Post("/settings/invoices/{design}/default", page(defaultinvoicedesigns.Store))
	route.Post("/settings/invoices/{design}/images", page(invoiceimages.Store)).Limits(web.Limits{Uploads: 12 << 20}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("invoice-image-upload"))
	route.Get("/organizations/{organization}/{file}", page(organizationfiles.Show))
	route.Get("/organizations/{organization}/invoices/{image}", page(invoiceimages.Show))

	// The vault, the buckets and new keys need the password again.
	route.Middleware(mobileauth.Elevated{}).Group(func(route *routing.Router) {
		route.Post("/whatsapp/api-keys", mobilebridge.With(whatsappapikeys.Store, mobilebridge.Options{Secret: "apiKey"})).Middleware(middleware.ThrottlePerMinute(10).WithBucket("mobile-key"))
		route.Post("/settings/mcp", mobilebridge.With(mcpkeys.Store, mobilebridge.Options{Secret: "mcpKey"})).Middleware(middleware.ThrottlePerMinute(10).WithBucket("mcp-key"))
		route.Get("/buckets", buckets.MobileIndex)
		route.Get("/buckets/{storage}/{bucket}", mobilebridge.With(buckets.Show, mobilebridge.Options{Skip: []string{"buckets", "metrics"}}))
		route.Get("/buckets/{storage}/{bucket}/metrics", buckets.MobileMetrics)
		route.Get("/buckets/{storage}/{bucket}/files", page(bucketfilecontents.Show)).Timeout(10 * time.Minute)
		route.Post("/buckets/{storage}/{bucket}/files", page(bucketfiles.Store)).Limits(web.Limits{Uploads: 100 << 20}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("bucket-upload"))
		route.Delete("/buckets/{storage}/{bucket}/files", page(bucketfiles.Destroy))
		route.Post("/buckets/{storage}/{bucket}/folders", page(bucketfolders.Store))
		route.Delete("/buckets/{storage}/{bucket}/folders", page(bucketfolders.Destroy))
		route.Get("/vault/logins", page(logins.Index))
		route.Post("/vault/logins", page(logins.Store))
		route.Get("/vault/logins/{login}", loginVault.Metadata(logins.Show))
		route.Post("/vault/logins/{login}/reveal", loginVault.Reveal(logins.Show)).Middleware(middleware.ThrottlePerMinute(30).WithBucket("mobile-reveal"))
		route.Patch("/vault/logins/{login}", loginVault.Keep(logins.Show, logins.Update))
		route.Delete("/vault/logins/{login}", page(logins.Destroy))
		route.Get("/vault/storage-keys", page(storagekeys.Index))
		route.Post("/vault/storage-keys", page(storagekeys.Store))
		route.Get("/vault/storage-keys/{key}", storageVault.Metadata(storagekeys.Show))
		route.Post("/vault/storage-keys/{key}/reveal", storageVault.Reveal(storagekeys.Show)).Middleware(middleware.ThrottlePerMinute(30).WithBucket("mobile-reveal"))
		route.Patch("/vault/storage-keys/{key}", storageVault.Keep(storagekeys.Show, storagekeys.Update))
		route.Delete("/vault/storage-keys/{key}", page(storagekeys.Destroy))
		route.Post("/vault/storage-keys/connection", page(storagekeyconnections.Store)).Middleware(middleware.ThrottlePerMinute(20).WithBucket("mobile-connection"))
		route.Get("/vault/email-accounts", page(emailaccounts.Index))
		route.Post("/vault/email-accounts", page(emailaccounts.Store))
		route.Get("/vault/email-accounts/{account}", emailVault.Metadata(emailaccounts.Show))
		route.Post("/vault/email-accounts/{account}/reveal", emailVault.Reveal(emailaccounts.Show)).Middleware(middleware.ThrottlePerMinute(30).WithBucket("mobile-reveal"))
		route.Patch("/vault/email-accounts/{account}", emailVault.Keep(emailaccounts.Show, emailaccounts.Update))
		route.Delete("/vault/email-accounts/{account}", page(emailaccounts.Destroy))
		route.Post("/vault/email-accounts/connection", page(emailaccountconnections.Store)).Middleware(middleware.ThrottlePerMinute(20).WithBucket("mobile-connection"))
		route.Get("/vault/cloudflare-tokens", page(cloudflaretokens.Index))
		route.Post("/vault/cloudflare-tokens", page(cloudflaretokens.Store))
		route.Get("/vault/cloudflare-tokens/{token}", cloudflareVault.Metadata(cloudflaretokens.Show))
		route.Post("/vault/cloudflare-tokens/{token}/reveal", cloudflareVault.Reveal(cloudflaretokens.Show)).Middleware(middleware.ThrottlePerMinute(30).WithBucket("mobile-reveal"))
		route.Patch("/vault/cloudflare-tokens/{token}", cloudflareVault.Keep(cloudflaretokens.Show, cloudflaretokens.Update))
		route.Delete("/vault/cloudflare-tokens/{token}", page(cloudflaretokens.Destroy))
		route.Post("/vault/cloudflare-tokens/connection", page(cloudflaretokenconnections.Store)).Middleware(middleware.ThrottlePerMinute(20).WithBucket("mobile-connection"))
	})
}
