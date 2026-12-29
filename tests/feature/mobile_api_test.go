package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type mobileChallenge struct {
	Challenge string `json:"challenge"`
	Code      string `json:"code"`
	Token     string `json:"token"`
}

func mobileLogin(client *laraveltest.Client, email, password string) *webtest.Response {
	return client.PostJSON("/api/v1/login", map[string]string{"email": email, "password": password, "device_name": "iPhone"})
}

func mobileVerify(client *laraveltest.Client, challenge string) *webtest.Response {
	return client.PostJSON("/api/v1/login/verify", map[string]string{"challenge": challenge})
}

func mobileRequest(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()
	login, err := model.Query[models.MobileLogin]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return fmt.Sprintf("/settings/devices/requests/%d", login.ID)
}

func mobileToken(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()
	phone := client.NewBrowser()
	started := mobileLogin(phone, user.Email, "password").AssertAccepted().JSON[mobileChallenge]()
	client.NewBrowser().ActingAs(user).PutJSON(mobileRequest(t, client, user), map[string]string{"code": started.Code}).AssertValid()

	return mobileVerify(phone, started.Challenge).AssertCreated().JSON[mobileChallenge]().Token
}

func mobileApp(t *testing.T, client *laraveltest.Client, user *models.User) *laraveltest.Client {
	t.Helper()

	return client.NewBrowser().WithToken(mobileToken(t, client, user))
}

func mobileClient(name string) map[string]any {
	return map[string]any{"type": "individual", "status": "active", "name": name, "country": "MA", "identifiers": map[string]string{}}
}

func mobileExpense(month, every int) map[string]any {
	return map[string]any{"type": "fixed", "name": "Rent", "amount": 250000, "month": month, "every": every}
}

func TestMobileAPINeedsATokenEverywhere(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, mcpKey := makeMCPKey(t, client, &user, "Claude")

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	for i, caller := range []*laraveltest.Client{
		client.NewBrowser(), browser, client.NewBrowser().WithToken("nope"),
		client.NewBrowser().WithToken(mcpKey), client.NewBrowser().WithToken("fla_" + strings.Repeat("a", 64)),
	} {
		for _, path := range []string{"/me", "/home", "/income/llc/2026", "/invoices", "/invoices/1",
			"/expenses/llc/2026", "/clients", "/clients/1", "/alerts", "/search?q=a"} {
			caller.WithIP(fmt.Sprintf("198.51.100.%d", 100+i)).GetJSON("/api/v1" + path).AssertUnauthorized()
		}
	}
	guest := client.NewBrowser().WithIP("198.51.100.9")
	for _, path := range []string{"/logout", "/expenses/llc/2026", "/clients", "/alerts/read"} {
		guest.PostJSON("/api/v1"+path, map[string]string{}).AssertUnauthorized()
	}
	guest.PutJSON("/api/v1/clients/1", map[string]string{}).AssertUnauthorized()
	guest.PatchJSON("/api/v1/alerts/1", map[string]string{}).AssertUnauthorized()
}

func TestMobileLoginNeedsApprovalFromTheWeb(t *testing.T) {
	client := tests.New(t)
	user, _ := createPasskeyUser(t, client)
	browser := client.NewBrowser().ActingAs(&user)

	started := mobileLogin(client, user.Email, "password").AssertAccepted().JSON[mobileChallenge]()
	if started.Token != "" || len(started.Challenge) != 64 || len(started.Code) != 6 {
		t.Fatalf("unexpected challenge %+v", started)
	}
	mobileVerify(client, started.Challenge).AssertAccepted().AssertJSONPath("status", "pending").AssertJSONMissingPath("token")
	client.AssertDatabaseEmpty("mobile_devices")
	client.AssertDatabaseHas("mobile_logins", db.Values{"hash": actions.HashAPIKey(started.Challenge)})

	path := mobileRequest(t, client, &user)
	stranger := client.Create(factories.User)
	client.NewBrowser().ActingAs(&stranger).PutJSON(path, map[string]string{"code": started.Code}).AssertNotFound()
	client.NewBrowser().ActingAs(&stranger).DeleteJSON(path).AssertNotFound()

	wrong := "000000"
	if started.Code == wrong {
		wrong = "111111"
	}
	browser.PutJSON(path, map[string]string{"code": wrong}).AssertInvalid("code")
	browser.Get("/settings/devices").AssertInertia("settings/MobileDevices").AssertPropCount("waiting", 1).
		AssertPropMissing("waiting.0.code")
	browser.PutJSON(path, map[string]string{"code": started.Code}).AssertValid()

	token := mobileVerify(client, started.Challenge).AssertCreated().JSON[mobileChallenge]().Token
	mobileVerify(client, started.Challenge).AssertUnauthorized()
	client.AssertDatabaseHas("mobile_devices", db.Values{"hash": actions.HashAPIKey(token), "user_id": user.ID})

	client.WithToken(token).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("user.email", user.Email).
		AssertDontSee(token).AssertDontSee(actions.HashAPIKey(token)).AssertDontSee("password")
	browser.Get("/settings/devices").AssertPropCount("devices", 1).AssertProp("devices.0.name", "iPhone").
		AssertDontSee(actions.HashAPIKey(token))

	for _, event := range []string{"login_requested", "code_failed", "login_approved", "device_added"} {
		client.AssertDatabaseHas("mobile_audits", db.Values{"user_id": user.ID, "event": event})
	}
	client.AssertDatabaseHas("alerts", db.Values{"user_id": user.ID, "title": "New phone signed in"})
}

func TestMobileLoginRequestsEndWhenDeniedExpiredOrGuessed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.NewBrowser().ActingAs(&user)

	started := mobileLogin(client, user.Email, "password").JSON[mobileChallenge]()
	browser.DeleteJSON(mobileRequest(t, client, &user)).AssertValid()
	mobileVerify(client, started.Challenge).AssertUnauthorized()
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "login_denied"})

	started = mobileLogin(client, user.Email, "password").JSON[mobileChallenge]()
	path := mobileRequest(t, client, &user)
	wrong := "000000"
	if started.Code == wrong {
		wrong = "111111"
	}
	for range 5 {
		browser.PutJSON(path, map[string]string{"code": wrong}).AssertInvalid("code")
	}
	mobileVerify(client, started.Challenge).AssertUnauthorized()

	started = mobileLogin(client, user.Email, "password").JSON[mobileChallenge]()
	client.Travel(11 * time.Minute)
	mobileVerify(client, started.Challenge).AssertUnauthorized()
	client.AssertDatabaseEmpty("mobile_devices")
}

func TestMobileTokensExpireSlideAndCanBeRevoked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	day := 24 * time.Hour

	phone := mobileApp(t, client, &user)
	for range 4 {
		client.Travel(20 * day)
		phone.GetJSON("/api/v1/me").AssertOK()
	}
	client.Travel(11 * day)
	phone.GetJSON("/api/v1/me").AssertUnauthorized()

	idle := mobileApp(t, client, &user)
	client.Travel(31 * day)
	idle.GetJSON("/api/v1/me").AssertUnauthorized()

	phone = mobileApp(t, client, &user)
	phone.PostJSON("/api/v1/logout", map[string]string{}).AssertNoContent()
	phone.GetJSON("/api/v1/me").AssertUnauthorized()
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "logged_out"})

	phone = mobileApp(t, client, &user)
	device, _ := model.Query[models.MobileDevice]().OrderByDesc("id").First(client.Context())
	path := fmt.Sprintf("/settings/devices/%d", device.ID)
	stranger := client.Create(factories.User)
	client.NewBrowser().ActingAs(&stranger).DeleteJSON(path).AssertNotFound()
	client.NewBrowser().ActingAs(&user).DeleteJSON(path).AssertValid()
	phone.GetJSON("/api/v1/me").AssertUnauthorized()
	client.AssertDatabaseHas("mobile_audits", db.Values{"event": "device_revoked"})

	phone = mobileApp(t, client, &user)
	if err := model.Update(client.Context(), &user, db.Values{"password": "changed"}); err != nil {
		t.Fatal(err)
	}
	phone.GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestMobileLoginFailuresLookAlikeAndLockOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	unverified := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })

	known := mobileLogin(client, user.Email, "wrong").AssertUnauthorized()
	unknown := mobileLogin(client, "nobody@example.com", "wrong").AssertUnauthorized()
	pending := mobileLogin(client, unverified.Email, "password").AssertUnauthorized()
	if known.Body != unknown.Body || known.Body != pending.Body {
		t.Fatalf("failures differ: %s / %s / %s", known.Body, unknown.Body, pending.Body)
	}
	client.AssertDatabaseHas("mobile_audits", db.Values{"user_id": user.ID, "event": "login_failed"})
	client.AssertDatabaseHas("mobile_audits", db.Values{"user_id": nil, "event": "login_failed"})

	for i := range 4 {
		mobileLogin(client.WithIP(fmt.Sprintf("198.51.100.%d", i+1)), user.Email, "wrong").AssertUnauthorized()
	}
	mobileLogin(client.WithIP("198.51.100.50"), user.Email, "password").AssertTooManyRequests()
	client.Travel(10 * time.Minute)
	mobileLogin(client.WithIP("198.51.100.50"), user.Email, "password").AssertTooManyRequests()
	client.Travel(16 * time.Minute)
	mobileLogin(client.WithIP("198.51.100.50"), user.Email, "password").AssertAccepted()

	sprayer := client.WithIP("203.0.113.5")
	for i := range 10 {
		mobileLogin(sprayer, fmt.Sprintf("user%d@example.com", i), "wrong").AssertUnauthorized()
	}
	client.Travel(10 * time.Minute)
	mobileLogin(sprayer, "another@example.com", "wrong").AssertTooManyRequests()
}

func TestMobileAPIIsRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Freeze()

	first, second := mobileApp(t, client, &user), mobileApp(t, client, &user)
	for range 120 {
		first.GetJSON("/api/v1/me").AssertOK()
	}
	first.GetJSON("/api/v1/me").AssertTooManyRequests()
	second.GetJSON("/api/v1/me").AssertOK()

	for range 20 {
		mobileVerify(client, "guess").AssertUnauthorized()
	}
	mobileVerify(client, "guess").AssertTooManyRequests()
}

func TestMobileAPIHasNoCORSOrCookies(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	phone := mobileApp(t, client, &user).WithHeader("Origin", "https://evil.example")

	phone.GetJSON("/api/v1/me").AssertOK().
		AssertHeaderMissing("Access-Control-Allow-Origin").
		AssertHeaderMissing("Set-Cookie").
		AssertHeader("Cache-Control", "no-store")
	mobileLogin(client, user.Email, "password").AssertHeaderMissing("Set-Cookie")
	client.GetJSON("/api/v1/missing").AssertHeader("Cache-Control", "no-store")

	preflight := httptest.NewRequest(http.MethodOptions, "/api/v1/login", nil)
	preflight.Header.Set("Origin", "https://evil.example")
	preflight.Header.Set("Access-Control-Request-Method", "POST")
	client.Do(preflight).AssertHeaderMissing("Access-Control-Allow-Origin")

	client.WithHeader("Origin", "https://other.example").GetJSON("/api/version").
		AssertHeaderPresent("Access-Control-Allow-Origin")
}

func TestMobileAPINeedsHTTPSInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "https://example.com"}))

	client.GetJSON("/api/v1/me").AssertForbidden()
	client.WithIP("203.0.113.7").WithHeader("X-Forwarded-Proto", "https").GetJSON("/api/v1/me").AssertForbidden()
	client.WithIP("10.0.1.5").WithHeader("X-Forwarded-Proto", "https").GetJSON("/api/v1/me").
		AssertUnauthorized().AssertHeaderContains("Strict-Transport-Security", "max-age=")
}

func TestMobileAPIReadsTheBooks(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	user := client.Create(factories.User)
	own := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	llc := client.Create(factories.Organization.For(&user, "user"))
	invoice := createInvoice(client, &own, "2026001")
	createProforma(client, &own, "PF2026001")
	account := createAccount(client, &llc, "Wise", "USD")
	createTransaction(client, &account, "2026-03-10", func(t *models.Transaction) { t.Amount = 50000 })
	createTransaction(client, &account, "2026-04-10", func(t *models.Transaction) { t.Amount = 20000 })
	if err := model.Create(client.Context(), &models.LockedMonth{OrganizationID: llc.ID, Year: 2026, Month: 3}); err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().ActingAs(&user).PutJSON("/income/declarations/2026/1", map[string]any{"declared_on": "2026-04-02"}).AssertValid()
	phone := mobileApp(t, client, &user)

	phone.GetJSON("/api/v1/home").AssertOK().
		AssertJSONPath("organizations.0.revenue", 100000).
		AssertJSONPath("organizations.1.revenue", 70000).
		AssertJSONPath("organizations.1.profit", 70000)

	phone.GetJSON("/api/v1/income/llc/2026").AssertOK().
		AssertJSONPath("totals.revenue", 70000).
		AssertJSONPath("months.2.locked", true).
		AssertJSONPath("months.3.locked", false).
		AssertJSONPath("accounts.0.balance", 70000).
		AssertJSONCount("entries", 2)
	phone.GetJSON("/api/v1/income/llc/2026?month=4").AssertJSONCount("entries", 1)
	phone.GetJSON("/api/v1/income/llc/2026?month=13").AssertBadRequest()
	phone.GetJSON("/api/v1/income/bank/2026").AssertNotFound()
	phone.GetJSON("/api/v1/income/self-employed/2026").AssertOK().
		AssertJSONPath("totals.revenue", 100000).
		AssertJSONPath("months.0.locked", true).
		AssertJSONPath("quarters.0.declared", true)

	phone.GetJSON("/api/v1/invoices").AssertOK().AssertJSONCount("invoices", 2).AssertJSONPath("invoices.0.status", "proforma")
	phone.GetJSON(fmt.Sprintf("/api/v1/invoices/%d", invoice.ID)).AssertOK().
		AssertJSONPath("status", "paid").AssertJSONPath("locked", true)

	alert := client.Create(factories.Alert.For(&user, "user"))
	phone.PatchJSON(fmt.Sprintf("/api/v1/alerts/%d", alert.ID), map[string]string{}).AssertOK()
	client.AssertDatabaseMissing("alerts", db.Values{"id": alert.ID, "read_at": nil})
	phone.PostJSON("/api/v1/alerts/read", map[string]string{}).AssertNoContent()
	phone.GetJSON("/api/v1/alerts").AssertJSONPath("unread", 0)
}

func TestMobileAPISavesClientsAndExpenses(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	user := client.Create(factories.User)
	own := client.Create(factories.Organization.State(factories.SelfEmployed).For(&user, "user"))
	llc := client.Create(factories.Organization.For(&user, "user"))
	createIncome(client, &own, "2026-03-10", 100000)
	client.NewBrowser().ActingAs(&user).PutJSON("/income/declarations/2026/1", map[string]any{"declared_on": "2026-04-02"}).AssertValid()
	if err := model.Create(client.Context(), &models.LockedMonth{OrganizationID: llc.ID, Year: 2026, Month: 6}); err != nil {
		t.Fatal(err)
	}
	phone := mobileApp(t, client, &user)

	saved := phone.PostJSON("/api/v1/clients", mobileClient("Sara")).AssertCreated().JSON[models.Client]()
	client.AssertDatabaseHas("clients", db.Values{"id": saved.ID, "user_id": user.ID, "name": "Sara"})
	path := fmt.Sprintf("/api/v1/clients/%d", saved.ID)
	phone.PutJSON(path, mobileClient("Sara B")).AssertOK().AssertJSONPath("name", "Sara B")
	phone.GetJSON(path).AssertJSONPath("name", "Sara B")
	phone.PostJSON("/api/v1/clients", mobileClient("")).AssertInvalid("name")
	french := mobileClient("Paris SAS")
	french["type"], french["country"] = "company", "FR"
	phone.PostJSON("/api/v1/clients", french).AssertInvalid("identifiers.registration_number")

	sheet := "/api/v1/expenses/self-employed/2026"
	phone.PostJSON(sheet, mobileExpense(11, 1)).AssertCreated().AssertJSONPath("total", 500000)
	phone.PostJSON(sheet, mobileExpense(5, 0)).AssertCreated().AssertJSONCount("lines", 2).AssertJSONPath("total", 750000)
	phone.PostJSON(sheet, mobileExpense(2, 0)).AssertInvalid("month")
	phone.PostJSON(sheet, mobileExpense(13, 0)).AssertInvalid("month")
	phone.PostJSON("/api/v1/expenses/llc/2026", mobileExpense(4, 1)).AssertInvalid("month")
	phone.GetJSON("/api/v1/expenses/llc/2026").AssertJSONPath("currency", "USD").AssertJSONCount("lines", 0)
}

func TestMobileAPIKeepsUsersApart(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	alice, bob := client.Create(factories.User), client.Create(factories.User)

	own := client.Create(factories.Organization.State(factories.SelfEmployed).For(&bob, "user"))
	llc := client.Create(factories.Organization.For(&bob, "user"))
	bobs := client.Create(factories.Client.For(&bob, "user"), func(c *models.Client) { c.Name = "Bobsecret" })
	invoice := createInvoice(client, &own, "BOB-1")
	account := createAccount(client, &llc, "Bobbank", "USD")
	createTransaction(client, &account, "2026-03-10")
	client.Create(factories.ExpenseSheet.For(&own, "organization"), func(s *models.ExpenseSheet) {
		s.Year = 2026
		s.Lines = db.NewJSON([]models.ExpenseLine{{ID: "a", Type: models.FixedExpense, Name: "Bobrent", Amounts: make([]int64, 12)}})
	})
	alert := client.Create(factories.Alert.For(&bob, "user"), func(a *models.Alert) { a.Title = "Bobalert" })

	phone := mobileApp(t, client, &alice)
	phone.GetJSON("/api/v1/me").AssertJSONPath("user.id", alice.ID)
	phone.GetJSON("/api/v1/home").AssertJSONPath("organizations.0.revenue", 0).AssertJSONPath("organizations.1.revenue", 0)
	phone.GetJSON("/api/v1/income/self-employed/2026").AssertJSONCount("entries", 0)
	phone.GetJSON("/api/v1/income/llc/2026").AssertJSONCount("entries", 0).AssertJSONCount("accounts", 0)
	phone.GetJSON("/api/v1/invoices").AssertJSONCount("invoices", 0)
	phone.GetJSON(fmt.Sprintf("/api/v1/invoices/%d", invoice.ID)).AssertNotFound()
	phone.GetJSON("/api/v1/clients").AssertJSONCount("clients", 0)
	phone.GetJSON(fmt.Sprintf("/api/v1/clients/%d", bobs.ID)).AssertNotFound()
	phone.PutJSON(fmt.Sprintf("/api/v1/clients/%d", bobs.ID), mobileClient("Taken")).AssertNotFound()
	client.AssertDatabaseHas("clients", db.Values{"id": bobs.ID, "name": "Bobsecret"})
	phone.GetJSON("/api/v1/expenses/self-employed/2026").AssertJSONCount("lines", 0)
	phone.PostJSON("/api/v1/expenses/self-employed/2026", mobileExpense(3, 0)).AssertCreated().AssertDontSee("Bobrent")
	mobileApp(t, client, &bob).GetJSON("/api/v1/expenses/self-employed/2026").AssertJSONCount("lines", 1)
	phone.GetJSON("/api/v1/alerts").AssertDontSee("Bobalert")
	phone.PatchJSON(fmt.Sprintf("/api/v1/alerts/%d", alert.ID), map[string]string{}).AssertNotFound()
	phone.PostJSON("/api/v1/alerts/read", map[string]string{}).AssertNoContent()
	client.AssertDatabaseHas("alerts", db.Values{"id": alert.ID, "read_at": nil})
	phone.GetJSON("/api/v1/search?q=bob").AssertOK().AssertDontSee("Bob")
}

func TestMobileAPIKeepsTheVaultOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Login.For(&user, "user"), func(l *models.Login) {
		l.Websites = db.JSON[[]string]{V: []string{"hiddenvault.com"}}
	})
	client.Create(factories.Client.For(&user, "user"), func(c *models.Client) { c.Name = "Hiddenclient" })
	phone := mobileApp(t, client, &user)

	phone.GetJSON("/api/v1/search?q=hidden").AssertOK().AssertSee("Hiddenclient").AssertDontSee("hiddenvault")
	phone.GetJSON("/api/v1/search").AssertBadRequest()
	phone.GetJSON("/api/v1/home").AssertDontSee("hiddenvault")
	phone.GetJSON("/api/v1/vault/logins").AssertStatus(http.StatusLocked).AssertDontSee("hiddenvault")
	phone.GetJSON("/api/v1/buckets").AssertStatus(http.StatusLocked)
}
