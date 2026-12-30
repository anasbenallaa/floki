package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type obj = map[string]any

type mobileDone struct {
	OK       bool   `json:"ok"`
	Message  string `json:"message"`
	Location string `json:"location"`
	Secret   string `json:"secret"`
}

func api(path string, args ...any) string { return "/api/v1" + fmt.Sprintf(path, args...) }

func mobileCall(c *laraveltest.Client, method, path string, body any) *webtest.Response {
	if body == nil {
		body = obj{}
	}
	switch method {
	case "POST":
		return c.PostJSON(path, body)
	case "PUT":
		return c.PutJSON(path, body)
	case "PATCH":
		return c.PatchJSON(path, body)
	case "DELETE":
		return c.DeleteJSON(path, body)
	}
	return c.GetJSON(path)
}

func elevate(c *laraveltest.Client) *laraveltest.Client {
	c.PostJSON(api("/elevation"), obj{"password": "password"}).AssertOK().AssertJSONPath("elevated", true)
	return c
}

func saved(res *webtest.Response) string {
	done := res.AssertOK().AssertJSONPath("ok", true).AssertHeaderMissing("Set-Cookie").JSON[mobileDone]()
	return "/api/v1" + done.Location
}

func refused(c *laraveltest.Client, path string, methods ...string) {
	for _, method := range methods {
		mobileCall(c, method, path, nil).AssertNotFound()
	}
}

func december(client *laraveltest.Client) {
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
}

var mobilePageRoutes = []struct {
	method, path string
	elevated     bool
}{
	{"GET", "/assistant", false},
	{"POST", "/assistant/messages", false},
	{"POST", "/assistant/messages/stream", false},
	{"POST", "/assistant/proposals/1/confirmation", false},
	{"DELETE", "/assistant/proposals/1", false},
	{"GET", "/elevation", false},
	{"POST", "/elevation", false},
	{"DELETE", "/elevation", false},
	{"DELETE", "/clients/1", false},
	{"PATCH", "/clients/statuses", false},
	{"GET", "/income/1/1/details", false},
	{"POST", "/income", false},
	{"PATCH", "/income/1", false},
	{"DELETE", "/income/1", false},
	{"PUT", "/income/1/receipt", false},
	{"PUT", "/income/declarations/1/1", false},
	{"GET", "/income/declarations/1/1/1", false},
	{"DELETE", "/income/declarations/1/1", false},
	{"POST", "/income/llc/transactions", false},
	{"PATCH", "/income/llc/transactions/1", false},
	{"DELETE", "/income/llc/transactions/1", false},
	{"POST", "/income/llc/wise-sync", false},
	{"PUT", "/income/llc/locked-months/1/1", false},
	{"DELETE", "/income/llc/locked-months/1/1", false},
	{"PUT", "/income/llc/filings/1/1", false},
	{"DELETE", "/income/llc/filings/1/1", false},
	{"GET", "/invoice-form", false},
	{"POST", "/invoices", false},
	{"GET", "/invoices/1/details", false},
	{"PATCH", "/invoices/1", false},
	{"DELETE", "/invoices/1", false},
	{"POST", "/invoices/1/confirmation", false},
	{"PUT", "/expenses/1/1/lines/1", false},
	{"DELETE", "/expenses/1/1/lines/1", false},
	{"GET", "/loans", false},
	{"POST", "/loans", false},
	{"GET", "/loans/1", false},
	{"PATCH", "/loans/1", false},
	{"DELETE", "/loans/1", false},
	{"POST", "/loans/1/payments", false},
	{"DELETE", "/loans/1/payments/1", false},
	{"GET", "/electricity", false},
	{"GET", "/electricity/create", false},
	{"POST", "/electricity", false},
	{"POST", "/electricity/preview", false},
	{"GET", "/electricity/1", false},
	{"PATCH", "/electricity/1", false},
	{"DELETE", "/electricity/1", false},
	{"POST", "/electricity/1/confirmation", false},
	{"DELETE", "/electricity/1/confirmation", false},
	{"PUT", "/electricity/1/payment", false},
	{"DELETE", "/electricity/1/payment", false},
	{"GET", "/uptime/http", false},
	{"GET", "/uptime/1/1", false},
	{"GET", "/whatsapp/clients", false},
	{"POST", "/whatsapp/clients", false},
	{"PATCH", "/whatsapp/clients/1", false},
	{"DELETE", "/whatsapp/clients/1", false},
	{"POST", "/whatsapp/clients/1/numbers", false},
	{"GET", "/whatsapp/numbers/1", false},
	{"PATCH", "/whatsapp/numbers/1", false},
	{"DELETE", "/whatsapp/numbers/1", false},
	{"POST", "/whatsapp/numbers/1/pairing", false},
	{"DELETE", "/whatsapp/numbers/1/pairing", false},
	{"GET", "/whatsapp/diagnostics", false},
	{"GET", "/whatsapp/send", false},
	{"POST", "/whatsapp/send", false},
	{"GET", "/whatsapp/api-keys", false},
	{"DELETE", "/whatsapp/api-keys/1", false},
	{"GET", "/settings/profile", false},
	{"PATCH", "/settings/profile", false},
	{"GET", "/settings/avatar", false},
	{"POST", "/settings/avatar", false},
	{"DELETE", "/settings/avatar", false},
	{"PUT", "/settings/password", false},
	{"GET", "/settings/passkeys", false},
	{"DELETE", "/settings/passkeys/1", false},
	{"GET", "/settings/devices", false},
	{"DELETE", "/settings/devices/1", false},
	{"DELETE", "/settings/devices/requests/1", false},
	{"GET", "/settings/mcp", false},
	{"DELETE", "/settings/mcp/1", false},
	{"GET", "/settings/self-employed", false},
	{"PATCH", "/settings/self-employed", false},
	{"GET", "/settings/llc", false},
	{"PATCH", "/settings/llc", false},
	{"POST", "/settings/1/documents", false},
	{"GET", "/settings/1/documents/1", false},
	{"DELETE", "/settings/1/documents/1", false},
	{"POST", "/settings/llc/accounts", false},
	{"PATCH", "/settings/llc/accounts/1", false},
	{"DELETE", "/settings/llc/accounts/1", false},
	{"GET", "/settings/electricity", false},
	{"PATCH", "/settings/electricity", false},
	{"GET", "/settings/invoices", false},
	{"POST", "/settings/invoices", false},
	{"GET", "/settings/invoices/1", false},
	{"PATCH", "/settings/invoices/1", false},
	{"DELETE", "/settings/invoices/1", false},
	{"POST", "/settings/invoices/1/default", false},
	{"POST", "/settings/invoices/1/images", false},
	{"GET", "/organizations/1/1", false},
	{"GET", "/organizations/1/invoices/1", false},
	{"POST", "/whatsapp/api-keys", true},
	{"POST", "/settings/mcp", true},
	{"GET", "/buckets", true},
	{"GET", "/buckets/1/1", true},
	{"GET", "/buckets/1/1/metrics", true},
	{"GET", "/buckets/1/1/files", true},
	{"POST", "/buckets/1/1/files", true},
	{"DELETE", "/buckets/1/1/files", true},
	{"POST", "/buckets/1/1/folders", true},
	{"DELETE", "/buckets/1/1/folders", true},
	{"GET", "/vault/logins", true},
	{"POST", "/vault/logins", true},
	{"GET", "/vault/logins/1", true},
	{"POST", "/vault/logins/1/reveal", true},
	{"PATCH", "/vault/logins/1", true},
	{"DELETE", "/vault/logins/1", true},
	{"GET", "/vault/storage-keys", true},
	{"POST", "/vault/storage-keys", true},
	{"GET", "/vault/storage-keys/1", true},
	{"POST", "/vault/storage-keys/1/reveal", true},
	{"PATCH", "/vault/storage-keys/1", true},
	{"DELETE", "/vault/storage-keys/1", true},
	{"POST", "/vault/storage-keys/connection", true},
	{"GET", "/vault/email-accounts", true},
	{"POST", "/vault/email-accounts", true},
	{"GET", "/vault/email-accounts/1", true},
	{"POST", "/vault/email-accounts/1/reveal", true},
	{"PATCH", "/vault/email-accounts/1", true},
	{"DELETE", "/vault/email-accounts/1", true},
	{"POST", "/vault/email-accounts/connection", true},
	{"GET", "/vault/cloudflare-tokens", true},
	{"POST", "/vault/cloudflare-tokens", true},
	{"GET", "/vault/cloudflare-tokens/1", true},
	{"POST", "/vault/cloudflare-tokens/1/reveal", true},
	{"PATCH", "/vault/cloudflare-tokens/1", true},
	{"DELETE", "/vault/cloudflare-tokens/1", true},
	{"POST", "/vault/cloudflare-tokens/connection", true},
}

func TestMobilePagesNeedATokenAndTheVaultNeedsElevation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	phone := mobileApp(t, client, &user)
	for i, route := range mobilePageRoutes {
		guest := client.NewBrowser().WithIP(fmt.Sprintf("10.%d.%d.1", i/200, i%200))
		mobileCall(guest, route.method, "/api/v1"+route.path, nil).AssertUnauthorized()
		if route.elevated {
			mobileCall(phone, route.method, "/api/v1"+route.path, nil).AssertStatus(http.StatusLocked).
				AssertJSONPath("code", "elevation_required")
		}
	}
}

func TestMobileElevationIsShortAndBoundToOneDevice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	phone, other := mobileApp(t, client, &user), mobileApp(t, client, &user)

	phone.GetJSON(api("/elevation")).AssertOK().AssertJSONPath("elevated", false)
	phone.PostJSON(api("/elevation"), obj{}).AssertInvalid("password")
	phone.PostJSON(api("/elevation"), obj{"password": "wrong"}).AssertInvalid("password")
	client.AssertDatabaseHas("mobile_audits", db.Values{"user_id": user.ID, "event": "elevation_failed"})

	elevate(phone)
	phone.GetJSON(api("/vault/logins")).AssertOK()
	other.GetJSON(api("/vault/logins")).AssertStatus(http.StatusLocked)
	client.Travel(14 * time.Minute)
	phone.GetJSON(api("/vault/logins")).AssertOK()
	client.Travel(2 * time.Minute)
	phone.GetJSON(api("/vault/logins")).AssertStatus(http.StatusLocked)

	elevate(phone)
	phone.DeleteJSON(api("/elevation")).AssertNoContent()
	phone.GetJSON(api("/buckets")).AssertStatus(http.StatusLocked)
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "elevated"})
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "elevation_ended"})

	for range 5 {
		phone.PostJSON(api("/elevation"), obj{"password": "wrong"}).AssertInvalid("password")
	}
	phone.PostJSON(api("/elevation"), obj{"password": "password"}).AssertTooManyRequests()
	other.PostJSON(api("/elevation"), obj{"password": "password"}).AssertTooManyRequests()
	other.PutJSON(api("/settings/password"), obj{"current_password": "password"}).AssertTooManyRequests()
	client.Travel(16 * time.Minute)
	elevate(phone)
}

func TestMobileLoans(t *testing.T) {
	client := tests.New(t)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	phone, thief := mobileApp(t, client, &user), mobileApp(t, client, &stranger)

	phone.PostJSON(api("/loans"), loanInput(obj{"amount": 0})).AssertInvalid("amount")
	saved(phone.PostJSON(api("/loans"), loanInput(nil)))
	loan, _ := model.Query[models.Loan]().First(client.Context())
	path := api("/loans/%d", loan.ID)

	phone.GetJSON(api("/loans")).AssertOK().AssertJSONPath("page", "loans/Index").AssertJSONPath("data.loans.0.name", "Sara").
		AssertJSONMissingPath("data.head").AssertHeader("Cache-Control", "no-store")
	phone.WithHeader("X-Inertia-Partial-Component", "loans/Index").WithHeader("X-Inertia-Partial-Data", "type").
		GetJSON(api("/loans")).AssertJSONCount("data.loans", 1)
	thief.GetJSON(api("/loans")).AssertJSONCount("data.loans", 0)
	refused(thief, path, "GET", "PATCH", "DELETE")
	refused(thief, path+"/payments", "POST")

	saved(phone.PatchJSON(path, loanInput(obj{"name": "Salma"})))
	phone.PostJSON(path+"/payments", obj{"amount": 999999, "date": "2026-04-01"}).AssertInvalid("amount")
	saved(phone.PostJSON(path+"/payments", obj{"amount": 4000, "date": "2026-04-01"}))
	phone.GetJSON(path).AssertJSONPath("data.loan.name", "Salma").AssertJSONPath("data.loan.payments.0.amount", 4000)
	payment, _ := model.Query[models.LoanPayment]().First(client.Context())
	refused(thief, fmt.Sprintf("%s/payments/%d", path, payment.ID), "DELETE")
	saved(phone.DeleteJSON(fmt.Sprintf("%s/payments/%d", path, payment.ID)))
	saved(phone.DeleteJSON(path))
	client.AssertDatabaseEmpty("loans")
}

func TestMobileElectricity(t *testing.T) {
	client := tests.New(t)
	december(client)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	phone, thief := mobileApp(t, client, &user), mobileApp(t, client, &stranger)

	phone.GetJSON(api("/settings/electricity")).AssertOK().AssertJSONPath("data.setting.tariff.day_basis", 30)
	settings := obj{"account_name": "Home", "meter_number": "SM-1", "starting_index": 0, "tariff": models.DefaultElectricityTariff()}
	saved(phone.PatchJSON(api("/settings/electricity"), settings))
	phone.PatchJSON(api("/settings/electricity"), obj{}).AssertInvalid("account_name")
	thief.GetJSON(api("/settings/electricity")).AssertDontSee("SM-1")

	phone.GetJSON(api("/electricity/create?year=2026&month=9")).AssertOK().AssertJSONPath("data.month.month", 9)
	phone.PostJSON(api("/electricity/preview"), electricityInput(nil)).AssertOK().AssertJSONPath("data.days", 30)
	phone.PostJSON(api("/electricity/preview"), obj{}).AssertUnprocessable()
	path := saved(phone.PostJSON(api("/electricity"), electricityInput(nil)))
	statement := latestElectricity(t, client)
	phone.PostJSON(api("/electricity/preview"), electricityInput(nil)).AssertInvalid("month")

	phone.GetJSON(api("/electricity")).AssertJSONCount("data.statements", 1)
	phone.GetJSON(path).AssertJSONPath("data.statement.total", statement.Total)
	thief.GetJSON(api("/electricity")).AssertJSONCount("data.statements", 0)
	thief.PostJSON(api("/electricity/preview"), electricityInput(obj{"statement_id": statement.ID})).AssertNotFound()
	refused(thief, path, "GET", "PATCH", "DELETE")
	refused(thief, path+"/confirmation", "POST", "DELETE")
	refused(thief, path+"/payment", "PUT", "DELETE")

	saved(phone.PatchJSON(path, electricityInput(obj{"notes": "Checked"})))
	saved(phone.PostJSON(path+"/confirmation", obj{}))
	phone.PatchJSON(path, electricityInput(nil)).AssertInvalid("status")
	saved(phone.PutJSON(path+"/payment", obj{"paid_on": "2026-10-05"}))
	phone.GetJSON(path).AssertJSONPath("data.statement.paid_on", "2026-10-05")
	saved(phone.DeleteJSON(path + "/payment"))
	saved(phone.DeleteJSON(path + "/confirmation"))
	saved(phone.DeleteJSON(path))
	client.AssertDatabaseEmpty("electricity_statements")
}

func TestMobileUptime(t *testing.T) {
	offline := tests.New(t)
	nobody := offline.Create(factories.User)
	mobileApp(t, offline, &nobody).GetJSON(api("/uptime")).AssertOK().AssertJSONPath("page", "uptime/Connect")

	client := tests.New(t, withUptimeKuma())
	httpclienttest.New(client).Respond("https://status.example.com/metrics", httpclienttest.Text(metrics)).PreventStrayRequests()
	user := client.Create(factories.User)
	phone := mobileApp(t, client, &user)

	phone.GetJSON(api("/uptime")).AssertOK().AssertJSONPath("data.uptime.problem", "").AssertSee("Server").
		AssertDontSee("uk1_secret").AssertDontSee("token=secret")
	phone.GetJSON(api("/uptime/http/1?period=day")).AssertOK().AssertJSONPath("data.period", "day").
		AssertJSONCount("data.history.parts", 48)
}

func TestMobileBuckets(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 7, 10, 30, 0, 0, time.UTC))
	httpclienttest.New(client).
		Respond("continuation-token=page-2*", httpclienttest.Text(lastPhotos)).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(photosFolder)).
		Respond("account.r2.cloudflarestorage.com/backups/*", httpclienttest.Text("a cat")).
		Respond(cloudflareAPI+"/graphql", r2Usage([]any{stored("2026-12-07T10:00:00Z", 2000, 12)}, []any{}, []any{})).
		PreventStrayRequests()
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	key := bucketKey(client, &user)
	phone, thief := elevate(mobileApp(t, client, &user)), elevate(mobileApp(t, client, &stranger))
	bucket := api("/buckets/%d/backups", key.ID)

	phone.GetJSON(api("/buckets")).AssertOK().AssertJSONPath("data.buckets.0.buckets.0", "backups").
		AssertDontSee("top-secret").AssertDontSee("key-id")
	phone.GetJSON(bucket+"?folder=photos").AssertOK().AssertJSONPath("data.folder", "photos").
		AssertJSONCount("data.listing.data", 3).AssertJSONPath("next.param", "after").AssertJSONPath("next.value", "page-2").
		AssertDontSee("top-secret")
	phone.GetJSON(bucket+"?folder=photos&after=page-2").AssertJSONPath("data.listing.data.0.name", "zebra.jpg").AssertJSONMissingPath("next")
	phone.GetJSON(bucket+"/metrics").AssertOK().AssertJSONPath("data.metrics", nil)
	phone.Get(bucket+"/files?path=photos/cat.jpg").AssertOK().AssertSee("a cat").AssertHeader("Cache-Control", "no-store")

	file := webtest.File{Field: "files[0]", Name: "cat.jpg", Content: []byte("a cat")}
	phone.Upload(bucket+"/files", url.Values{"folder": {"photos"}}, file).AssertOK().AssertJSONPath("message", "File uploaded")
	phone.PostJSON(bucket+"/folders", obj{"name": "a/b"}).AssertInvalid("name")
	saved(phone.PostJSON(bucket+"/folders", obj{"folder": "photos", "name": "new"}))
	saved(phone.DeleteJSON(bucket + "/files?path=photos/cat.jpg"))
	saved(phone.DeleteJSON(bucket + "/folders?path=photos/new"))

	thief.GetJSON(api("/buckets")).AssertJSONCount("data.buckets", 0)
	refused(thief, bucket, "GET")
	refused(thief, bucket+"/metrics", "GET")
	refused(thief, bucket+"/files?path=a", "GET", "DELETE")
	refused(thief, bucket+"/folders?path=a", "POST", "DELETE")
	thief.Upload(bucket+"/files", nil, file).AssertNotFound()

	token := nexudevToken(client, &user)
	metricsPath := "/api/v1" + cloudflareBucketURL(token.ID, acmeAccount, "backups") + "/metrics?period=day"
	phone.GetJSON(metricsPath).AssertOK().AssertJSONPath("data.metrics.storage", 2000).AssertDontSee("cf-secret")
	thief.GetJSON(metricsPath).AssertNotFound()
}

func TestMobileWhatsApp(t *testing.T) {
	client, _ := whatsappApp(t)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	phone, thief := mobileApp(t, client, &user), elevate(mobileApp(t, client, &stranger))

	phone.PostJSON(api("/whatsapp/clients"), obj{}).AssertInvalid("name")
	saved(phone.PostJSON(api("/whatsapp/clients"), obj{"name": "Shop"}))
	waClient, _ := model.Query[models.WhatsappClient]().First(client.Context())
	clientPath := api("/whatsapp/clients/%d", waClient.ID)
	saved(phone.PatchJSON(clientPath, obj{"name": "Store"}))

	pairing := saved(phone.PostJSON(clientPath+"/numbers", obj{"name": "Sales"}))
	phone.GetJSON(pairing).AssertOK().AssertJSONPath("data.number.status", "pairing").
		AssertJSONPath("data.number.qr", "2@fake-qr-token").AssertHeader("Cache-Control", "no-store")
	phone.GetJSON(api("/whatsapp/clients")).AssertJSONPath("data.clients.0.name", "Store").
		AssertJSONPath("data.clients.0.numbers.0.name", "Sales").AssertDontSee("fake-qr-token")
	saved(phone.PatchJSON(pairing, obj{"name": "Sales 2"}))
	phone.PostJSON(pairing+"/pairing", obj{"phone": "abc"}).AssertInvalid("phone")
	saved(phone.PostJSON(pairing+"/pairing", obj{"phone": ""}))
	saved(phone.DeleteJSON(pairing + "/pairing"))

	linked, number := linkedNumber(client, &user)
	message := obj{"number_id": number.ID, "to": "+212600111222", "kind": "text", "text": "Hello"}
	saved(phone.PostJSON(api("/whatsapp/send"), message))
	phone.PostJSON(api("/whatsapp/send"), obj{"number_id": number.ID}).AssertInvalid("to")
	phone.GetJSON(api("/whatsapp/send")).AssertOK().AssertJSONPath("data.log.total", 1).AssertJSONPath("data.log.data.0.body", "Hello")
	phone.GetJSON(api("/whatsapp/diagnostics")).AssertOK().AssertSee("checks")

	phone.PostJSON(api("/whatsapp/api-keys"), obj{"client_id": linked.ID, "name": "API"}).AssertStatus(http.StatusLocked)
	elevate(phone)
	secret := phone.PostJSON(api("/whatsapp/api-keys"), obj{"client_id": linked.ID, "name": "API"}).AssertOK().JSON[mobileDone]().Secret
	if secret == "" {
		t.Fatal("no key was returned")
	}
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "key_created"})
	phone.GetJSON(api("/whatsapp/api-keys")).AssertJSONPath("data.apiKeys.0.name", "API").AssertDontSee(secret)
	key, _ := model.Query[models.WhatsappAPIKey]().First(client.Context())
	keyPath := api("/whatsapp/api-keys/%d", key.ID)

	thief.GetJSON(api("/whatsapp/clients")).AssertJSONCount("data.clients", 0)
	thief.GetJSON(api("/whatsapp/api-keys")).AssertJSONCount("data.apiKeys", 0)
	thief.GetJSON(api("/whatsapp/send")).AssertJSONPath("data.log.total", 0)
	thief.GetJSON(api("/whatsapp/diagnostics")).AssertDontSee("Sales 2")
	if res := thief.PostJSON(api("/whatsapp/send"), message); res.Status < 400 {
		t.Fatalf("a stranger sent a message: %s", res.Body)
	}
	if res := thief.PostJSON(api("/whatsapp/api-keys"), obj{"client_id": linked.ID, "name": "x"}); res.Status < 400 {
		t.Fatalf("a stranger made a key: %s", res.Body)
	}
	refused(thief, clientPath, "PATCH", "DELETE")
	refused(thief, clientPath+"/numbers", "POST")
	refused(thief, pairing, "GET", "PATCH", "DELETE")
	refused(thief, pairing+"/pairing", "POST", "DELETE")
	refused(thief, keyPath, "DELETE")

	saved(phone.DeleteJSON(keyPath))
	saved(phone.DeleteJSON(pairing))
	saved(phone.DeleteJSON(clientPath))
}

func TestMobileVault(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", verifiedToken("token-id")).
		Respond(cloudflareAPI+"/accounts?*", cloudflareAccounts()).
		Respond("https://api.resend.com/domains", httpclienttest.JSON(obj{"object": "list", "data": []obj{{"name": "acme.test", "status": "verified"}}})).
		Respond("https://s3.example.com/*", httpclienttest.Text(emptyFolder)).
		PreventStrayRequests()
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	phone, thief := elevate(mobileApp(t, client, &user)), elevate(mobileApp(t, client, &stranger))

	cases := []struct {
		path, list, prop, field, label string
		input                          obj
		connection                     bool
	}{
		{"logins", "logins", "login", "password", "username", obj{"websites": []string{"example.com"}, "username": "me", "password": "hush-1"}, false},
		{"storage-keys", "storageKeys", "storageKey", "secret_access_key", "name", obj{"name": "S3", "endpoint": "https://s3.example.com", "bucket": "backups", "access_key_id": "hush-id", "secret_access_key": "hush-2"}, true},
		{"email-accounts", "emailAccounts", "emailAccount", "api_key", "name", obj{"name": "Mail", "provider": "resend", "api_key": "hush-3", "domain": "acme.test"}, true},
		{"cloudflare-tokens", "cloudflareTokens", "cloudflareToken", "token", "name", obj{"name": "CF", "token": "hush-4"}, true},
	}
	for _, c := range cases {
		base := api("/vault/%s", c.path)
		c.input["notes"] = "hush-notes"
		phone.PostJSON(base, obj{}).AssertUnprocessable()
		saved(phone.PostJSON(base, c.input))
		if c.connection {
			phone.PostJSON(base+"/connection", obj{}).AssertUnprocessable()
			phone.PostJSON(base+"/connection", c.input).AssertOK().AssertJSONPath("data.connected", true).AssertDontSee("hush")
		}

		list := phone.GetJSON(base).AssertOK().AssertDontSee("hush").JSON[struct {
			Data map[string]any `json:"data"`
		}]()
		entry := list.Data[c.list].([]any)[0].(map[string]any)
		path := fmt.Sprintf("%s/%d", base, int64(entry["id"].(float64)))

		phone.GetJSON(path).AssertOK().AssertSee(c.field).AssertJSONMissingPath("data." + c.prop + "." + c.field).AssertDontSee("hush")
		phone.PostJSON(path+"/reveal", obj{"field": c.field}).AssertOK().AssertHeader("Cache-Control", "no-store").
			AssertJSONPath("data.secrets."+c.field, c.input[c.field]).AssertDontSee("hush-notes")
		phone.PostJSON(path+"/reveal", obj{"field": "id"}).AssertUnprocessable()

		edit := obj{}
		for k, v := range c.input {
			edit[k] = v
			if s, ok := v.(string); ok && strings.HasPrefix(s, "hush") {
				edit[k] = nil
			}
		}
		edit[c.label] = "renamed"
		saved(phone.PatchJSON(path, edit))
		phone.GetJSON(path).AssertJSONPath("data."+c.prop+"."+c.label, "renamed")
		phone.PostJSON(path+"/reveal", obj{}).AssertJSONPath("data.secrets."+c.field, c.input[c.field]).
			AssertJSONPath("data.secrets.notes", "hush-notes")

		thief.GetJSON(base).AssertJSONCount("data."+c.list, 0)
		refused(thief, path, "GET", "PATCH", "DELETE")
		refused(thief, path+"/reveal", "POST")
		saved(phone.DeleteJSON(path))
		phone.GetJSON(path).AssertNotFound()
	}
	audits, _ := model.Query[models.MobileAudit]().WhereEq("event", "secret_revealed").Get(client.Context())
	if len(audits) != 8 || strings.Contains(*audits[0].Device, "hush") {
		t.Fatalf("unexpected audits: %d", len(audits))
	}
}

func TestMobileAccountSettings(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	phone, thief := mobileApp(t, client, &user), mobileApp(t, client, &stranger)

	phone.GetJSON(api("/settings/profile")).AssertOK().AssertJSONPath("data.user.email", user.Email).AssertDontSee(user.Password)
	saved(phone.PatchJSON(api("/settings/profile"), obj{"name": "Anas", "email": user.Email}))
	phone.PatchJSON(api("/settings/profile"), obj{"name": "Anas", "email": "new@example.com"}).AssertInvalid("current_password")
	phone.Patch(api("/settings/profile"), url.Values{"name": {"x"}}).AssertStatus(http.StatusUnsupportedMediaType)

	phone.Get(api("/settings/avatar")).AssertNotFound()
	saved(phone.Upload(api("/settings/avatar"), nil, webtest.FakeImage("avatar", "me.png", 64, 64)))
	phone.Get(api("/settings/avatar")).AssertOK()
	thief.Get(api("/settings/avatar")).AssertNotFound()
	saved(phone.DeleteJSON(api("/settings/avatar")))

	passkey := client.Create(factories.Passkey.For(&user, "user"), func(p *models.Passkey) { p.Name = "Laptop" })
	phone.GetJSON(api("/settings/passkeys")).AssertJSONPath("data.passkeys.0.name", "Laptop")
	thief.GetJSON(api("/settings/passkeys")).AssertJSONCount("data.passkeys", 0)
	passkeyPath := api("/settings/passkeys/%d", passkey.ID)
	thief.DeleteJSON(passkeyPath, obj{"password": "password"}).AssertNotFound()
	phone.DeleteJSON(passkeyPath, obj{"password": "wrong"}).AssertInvalid("password")
	saved(phone.DeleteJSON(passkeyPath, obj{"password": "password"}))

	elevate(phone)
	secret := phone.PostJSON(api("/settings/mcp"), obj{"name": "Claude"}).AssertOK().JSON[mobileDone]().Secret
	if secret == "" {
		t.Fatal("no MCP key")
	}
	phone.GetJSON(api("/settings/mcp")).AssertJSONPath("data.mcpKeys.0.name", "Claude").AssertDontSee(secret)
	thief.GetJSON(api("/settings/mcp")).AssertJSONCount("data.mcpKeys", 0)
	key, _ := model.Query[models.MCPKey]().First(client.Context())
	refused(thief, api("/settings/mcp/%d", key.ID), "DELETE")
	saved(phone.DeleteJSON(api("/settings/mcp/%d", key.ID)))

	mobileApp(t, client, &user)
	second, _ := model.Query[models.MobileDevice]().OrderByDesc("id").First(client.Context())
	phone.GetJSON(api("/settings/devices")).AssertJSONCount("data.devices", 2).AssertDontSee(second.Hash)
	refused(thief, api("/settings/devices/%d", second.ID), "DELETE")
	saved(phone.DeleteJSON(api("/settings/devices/%d", second.ID)))
	mobileLogin(client.NewBrowser(), user.Email, "password").AssertAccepted()
	waiting := "/api/v1" + mobileRequest(t, client, &user)
	phone.PutJSON(waiting, obj{"code": "123456"}).AssertStatus(http.StatusMethodNotAllowed)
	refused(thief, waiting, "DELETE")
	saved(phone.DeleteJSON(waiting))

	change := obj{"current_password": "nope", "password": "new-password", "password_confirmation": "new-password"}
	phone.PutJSON(api("/settings/password"), change).AssertInvalid("current_password")
	change["current_password"] = "password"
	saved(phone.PutJSON(api("/settings/password"), change))
	phone.GetJSON(api("/me")).AssertUnauthorized()
	thief.GetJSON(api("/me")).AssertOK()
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "password_changed"})
	mobileLogin(client.NewBrowser(), user.Email, "new-password").AssertAccepted()
}

func TestMobileOrganizationSettings(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	december(client)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	llc := client.Create(factories.Organization.For(&user, "user"), func(o *models.Organization) {
		o.FormedOn = &date.Date{Year: 2026, Month: time.September, Day: 21}
	})
	phone, thief := mobileApp(t, client, &user), mobileApp(t, client, &stranger)

	phone.GetJSON(api("/settings/llc")).AssertOK().AssertJSONPath("data.annualReport.deadline", "annual_report")
	saved(phone.PatchJSON(api("/settings/llc"), obj{"name": "Nexudev LLC", "formed_on": "2026-09-21", "ein": "12-3456789"}))
	phone.PatchJSON(api("/settings/llc"), obj{"name": "x", "ein": "1"}).AssertInvalid("ein")
	saved(phone.Upload(api("/settings/self-employed"), url.Values{"_method": {"PATCH"}, "name": {"Studio"}}, webtest.FakeImage("logo", "logo.png", 16, 16)))
	phone.PatchJSON(api("/settings/self-employed"), obj{}).AssertInvalid("name")
	own, _ := model.Query[models.Organization]().WhereEq("user_id", user.ID).WhereEq("type", "self-employed").First(client.Context())
	logo := api("/organizations/%d/%s", own.ID, strings.TrimPrefix(*own.LogoPath, own.Directory()+"/"))
	phone.Get(logo).AssertOK()
	thief.Get(logo).AssertNotFound()
	phone.GetJSON(api("/settings/self-employed")).AssertJSONPath("data.organization.name", "Studio")
	thief.GetJSON(api("/settings/llc")).AssertDontSee("Nexudev")
	thief.GetJSON(api("/settings/self-employed")).AssertDontSee("Studio")

	filing := api("/income/llc/filings/form_5472/2026")
	thief.PutJSON(filing, obj{"filed_on": "2026-11-30"}).AssertNotFound()
	saved(phone.PutJSON(filing, obj{"filed_on": "2026-11-30"}))
	client.AssertDatabaseHas("filings", db.Values{"organization_id": llc.ID})
	saved(phone.DeleteJSON(filing))
	client.AssertDatabaseEmpty("filings")

	saved(phone.Upload(api("/settings/llc/documents"), url.Values{"type": {"ein_letter"}, "title": {"Letter"}}, letter))
	phone.Upload(api("/settings/llc/documents"), url.Values{"type": {"ein_letter"}}).AssertInvalid("file")
	document, _ := model.Query[models.Document]().First(client.Context())
	docPath := api("/settings/llc/documents/%d", document.ID)
	phone.Get(docPath).AssertOK().AssertSee("%PDF")
	refused(thief, docPath, "GET", "DELETE")
	saved(phone.DeleteJSON(docPath))

	saved(phone.PostJSON(api("/settings/llc/accounts"), accountInput(nil)))
	phone.PostJSON(api("/settings/llc/accounts"), obj{}).AssertInvalid("name")
	account, _ := model.Query[models.Account]().First(client.Context())
	accountPath := api("/settings/llc/accounts/%d", account.ID)
	saved(phone.PatchJSON(accountPath, accountInput(obj{"name": "Bank"})))
	phone.GetJSON(api("/settings/llc")).AssertJSONPath("data.accounts.0.name", "Bank")
	refused(thief, accountPath, "PATCH", "DELETE")
	saved(phone.DeleteJSON(accountPath))

	design := saved(phone.PostJSON(api("/settings/invoices"), obj{"organization": "self-employed", "name": "Classic", "layout": invoiceLayout}))
	other := saved(phone.PostJSON(api("/settings/invoices"), obj{"organization": "self-employed", "name": "Modern", "layout": invoiceLayout}))
	phone.PostJSON(api("/settings/invoices"), obj{}).AssertInvalid("name")
	phone.GetJSON(api("/settings/invoices")).AssertSee("Classic")
	phone.GetJSON(design).AssertJSONPath("data.design.name", "Classic")
	saved(phone.PatchJSON(design, obj{"name": "Classic 2"}))
	saved(phone.PostJSON(other+"/default", obj{}))
	phone.GetJSON(other).AssertJSONPath("data.design.is_default", true)
	image := phone.Upload(design+"/images", nil, webtest.FakeImage("image", "paper.png", 8, 8)).AssertCreated().JSON[struct {
		Data struct {
			Path string `json:"path"`
		} `json:"data"`
	}]().Data.Path
	imagePath := api("/organizations/%d/invoices/%s", own.ID, image[strings.LastIndex(image, "/")+1:])
	phone.Get(imagePath).AssertOK()
	thief.Get(imagePath).AssertNotFound()
	thief.GetJSON(api("/settings/invoices")).AssertDontSee("Classic")
	refused(thief, design, "GET", "PATCH", "DELETE")
	refused(thief, design+"/default", "POST")
	refused(thief, design+"/images", "POST")
	saved(phone.DeleteJSON(design))
}

func TestMobileBookWrites(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	december(client)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	own := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	llc := client.Create(factories.Organization.For(&user, "user"))
	phone, thief := mobileApp(t, client, &user), mobileApp(t, client, &stranger)

	customer := client.Create(factories.Client.For(&user, "user"))
	saved(phone.PatchJSON(api("/clients/statuses"), obj{"clients": []int64{customer.ID}, "status": "archived"}))
	client.AssertDatabaseHas("clients", db.Values{"id": customer.ID, "status": "archived"})
	refused(thief, api("/clients/%d", customer.ID), "DELETE")
	saved(phone.DeleteJSON(api("/clients/%d", customer.ID)))

	saved(phone.PostJSON(api("/income"), incomeInput(nil)))
	phone.PostJSON(api("/income"), obj{}).AssertUnprocessable()
	income, _ := model.Query[models.Income]().First(client.Context())
	incomePath := api("/income/%d", income.ID)
	phone.GetJSON(api("/income/self-employed/2026/details")).AssertOK().AssertJSONPath("data.books.quarters.0.revenue", 100000)
	thief.GetJSON(api("/income/self-employed/2026/details")).AssertJSONPath("data.books.quarters.0.revenue", 0)
	refused(thief, incomePath, "PATCH", "DELETE")
	refused(thief, incomePath+"/receipt", "PUT")
	saved(phone.PatchJSON(incomePath, incomeInput(obj{"client_name": "Omar"})))
	phone.PutJSON(incomePath+"/receipt", obj{"received_on": "2026-03-12", "amount": 1000}).AssertInvalid("amount")

	declaration := api("/income/declarations/2026/1")
	proof := webtest.File{Field: "proof", Name: "d.pdf", Content: []byte("%PDF-1.7\n%%EOF")}
	saved(phone.Upload(declaration, url.Values{"_method": {"PUT"}, "declared_on": {"2026-04-05"}}, proof))
	phone.Get(declaration + "/proof").AssertOK()
	thief.Get(declaration + "/proof").AssertNotFound()
	phone.DeleteJSON(incomePath).AssertInvalid("received_on")
	saved(phone.DeleteJSON(declaration))
	saved(phone.DeleteJSON(incomePath))

	account := createAccount(client, &llc, "Wise", "USD")
	input := transactionInput(obj{"account_id": account.ID})
	saved(phone.PostJSON(api("/income/llc/transactions"), input))
	phone.PostJSON(api("/income/llc/transactions"), obj{}).AssertInvalid("type")
	transaction, _ := model.Query[models.Transaction]().First(client.Context())
	txPath := api("/income/llc/transactions/%d", transaction.ID)
	phone.GetJSON(api("/income/llc/2026/details")).AssertOK().AssertJSONPath("data.ledger.months.2.revenue", 120000)
	refused(thief, txPath, "PATCH", "DELETE")
	saved(phone.PatchJSON(txPath, input))
	saved(phone.PutJSON(api("/income/llc/locked-months/2026/3"), obj{}))
	phone.DeleteJSON(txPath).AssertForbidden()
	saved(phone.DeleteJSON(api("/income/llc/locked-months/2026/3")))
	saved(phone.DeleteJSON(txPath))
	saved(phone.PostJSON(api("/income/llc/wise-sync"), obj{}))

	phone.GetJSON(api("/invoice-form")).AssertOK().AssertJSONPath("page", "invoices/Create")
	invoicePath := saved(phone.PostJSON(api("/invoices"), invoiceInput(nil)))
	phone.PostJSON(api("/invoices"), invoiceInput(nil)).AssertInvalid("number")
	phone.GetJSON(invoicePath+"/details").AssertJSONPath("data.invoice.proforma", true)
	refused(thief, invoicePath, "PATCH", "DELETE")
	refused(thief, invoicePath+"/details", "GET")
	refused(thief, invoicePath+"/confirmation", "POST")
	saved(phone.PatchJSON(invoicePath, invoiceInput(obj{"client_name": "Omar"})))
	saved(phone.PostJSON(invoicePath+"/confirmation", obj{"paid_on": "2026-11-20"}))
	phone.GetJSON(invoicePath).AssertJSONPath("status", "paid")
	draft := createProforma(client, &own, "PF2026009")
	saved(phone.DeleteJSON(api("/invoices/%d", draft.ID)))

	amounts := make([]int64, 12)
	amounts[2], amounts[5] = 100, 200
	client.Create(factories.ExpenseSheet.For(&llc, "organization"), func(s *models.ExpenseSheet) {
		s.Year = 2026
		s.Lines = db.NewJSON([]models.ExpenseLine{{ID: "a", Type: models.FixedExpense, Name: "Rent", Amounts: amounts}})
	})
	if err := model.Create(client.Context(), &models.LockedMonth{OrganizationID: llc.ID, Year: 2026, Month: 3}); err != nil {
		t.Fatal(err)
	}
	linePath := api("/expenses/llc/2026/lines/a")
	line := obj{"id": "a", "type": "fixed", "name": "Office", "amounts": amounts}
	thief.PutJSON(linePath, line).AssertNotFound()
	thief.DeleteJSON(linePath).AssertNotFound()
	amounts[5] = 300
	phone.PutJSON(linePath, line).AssertOK().AssertJSONPath("total", 400).AssertJSONPath("lines.0.name", "Office")
	phone.PutJSON(linePath, obj{}).AssertInvalid("name")
	amounts[2] = 0
	phone.PutJSON(linePath, line).AssertInvalid("amounts")
	phone.DeleteJSON(linePath).AssertInvalid("amounts")
	saved(phone.DeleteJSON(api("/income/llc/locked-months/2026/3")))
	phone.DeleteJSON(linePath).AssertOK().AssertJSONCount("lines", 0)
}

func TestMobileAssistant(t *testing.T) {
	deepSeek := &fakeDeepSeek{}
	client := deepSeek.app(t)
	user, _, account := llcOwner(client)
	stranger := client.Create(factories.User)
	deepSeek.answers = []string{
		calling("create-transaction", expense(account, "2026-03-12")), saying("Confirm?"),
		calling("create-transaction", expense(account, "2026-03-13")), saying("Confirm again?"),
	}
	phone, thief := mobileApp(t, client, &user), mobileApp(t, client, &stranger)

	phone.GetJSON(api("/assistant")).AssertOK().AssertJSONPath("configured", true)
	phone.PostJSON(api("/assistant/messages"), obj{}).AssertInvalid("message")
	reply := decodeReply[chatReply](t, phone.PostJSON(api("/assistant/messages"), obj{"message": "add 25.5"}))
	first := reply.Proposals[0].ID
	thief.PostJSON(api("/assistant/messages"), obj{"message": "hi", "conversation_id": reply.ConversationID}).AssertNotFound()
	refused(thief, "/api/v1"+confirmation(first), "POST")
	refused(thief, api("/assistant/proposals/%d", first), "DELETE")
	phone.PostJSON("/api/v1"+confirmation(first), obj{}).AssertOK().AssertJSONPath("status", "saved")

	reply = decodeReply[chatReply](t, phone.PostJSON(api("/assistant/messages"), obj{"message": "again", "conversation_id": reply.ConversationID}))
	for _, p := range reply.Proposals {
		if p.ID != first {
			phone.DeleteJSON(api("/assistant/proposals/%d", p.ID)).AssertOK().AssertJSONPath("status", "cancelled")
		}
	}
	if countTransactions(t, client) != 2 {
		t.Fatal("expected exactly one confirmed transaction")
	}
}

func TestMobileAssistantStreamsItsAnswer(t *testing.T) {
	deepSeek := &fakeDeepSeek{answers: []string{saying("Salam, labas?")}}
	client := deepSeek.app(t)
	user := client.Create(factories.User)
	phone := mobileApp(t, client, &user)

	res := phone.PostJSON(api("/assistant/messages/stream"), obj{"message": "Salam"})
	if res.Status != 200 || !strings.Contains(res.Body, "event: delta") || !strings.Contains(res.Body, "event: done") ||
		!strings.Contains(res.Body, "Salam, labas?") {
		t.Fatalf("the mobile stream answered %d: %s", res.Status, res.Body)
	}
	for name, want := range map[string]string{
		"Content-Type": "text/event-stream", "X-Accel-Buffering": "no", "Cache-Control": "no-store",
	} {
		if got := res.Header.Get(name); !strings.HasPrefix(got, want) {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}

	// The answer was saved to the conversation, like the plain request.
	phone.GetJSON(api("/assistant")).AssertOK().AssertJSONCount("messages", 2)

	// Another phone can't continue this conversation.
	stranger := client.Create(factories.User)
	deepSeek.answers = []string{saying("Hi")}
	other := mobileApp(t, client, &stranger).PostJSON(api("/assistant/messages/stream"),
		obj{"message": "hi", "conversation_id": decodeReply[chatReply](t, phone.GetJSON(api("/assistant"))).ConversationID})
	if !strings.Contains(other.Body, "event: error") || strings.Contains(other.Body, "event: done") {
		t.Errorf("a stranger's stream answered %d: %s", other.Status, other.Body)
	}
}
