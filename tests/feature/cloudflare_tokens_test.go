package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	cloudflareAPI = "https://api.cloudflare.com/client/v4"
	acmeAccount   = "0123456789abcdef0123456789abcdef"
	labsAccount   = "fedcba9876543210fedcba9876543210"
)

// cloudflareResult answers like Cloudflare's API does when it takes a request.
func cloudflareResult(result any) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"success": true, "errors": []any{}, "result": result})
}

// cloudflareRefusal answers like Cloudflare's API does when it refuses a request.
func cloudflareRefusal(status int, message string) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{
		"success": false, "errors": []any{map[string]any{"code": 10000, "message": message}}, "result": nil,
	}).WithStatus(status)
}

func cloudflareAccounts(accounts ...map[string]any) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{
		"success": true, "errors": []any{}, "result": accounts,
		"result_info": map[string]any{"page": 1, "per_page": 50, "count": len(accounts), "total_count": len(accounts)},
	})
}

// r2Buckets answers the buckets of an account, with eu as the ones that stay in the European Union.
func r2Buckets(names []string, eu ...string) httpclienttest.AnswerFunc {
	return func(req *httpclienttest.Request) httpclienttest.Answer {
		listed := names
		if req.HasHeader("cf-r2-jurisdiction", "eu") {
			listed = eu
		}

		buckets := []map[string]any{}
		for _, name := range listed {
			buckets = append(buckets, map[string]any{"name": name, "creation_date": "2026-01-01T00:00:00.000Z"})
		}

		return cloudflareResult(map[string]any{"buckets": buckets})
	}
}

func verifiedToken(id string) httpclienttest.Response {
	return cloudflareResult(map[string]any{"id": id, "status": "active"})
}

func TestUsersCanSaveACloudflareToken(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", verifiedToken("token-id")).
		PreventStrayRequests()
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/cloudflare-tokens", url.Values{
			"name":  {"Nexudev"},
			"tag":   {"Production"},
			"token": {"cf-secret"},
			"notes": {"Opens every account"},
		}).
		AssertRedirect("/vault/cloudflare-tokens").
		AssertFlash("toast", "Cloudflare token saved")
	cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet && req.URL == cloudflareAPI+"/user/tokens/verify" &&
			req.HasHeader("Authorization", "Bearer cf-secret")
	})

	token, err := model.Query[models.CloudflareToken]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.UserID != user.ID || token.Name != "Nexudev" || *token.Tag != "Production" ||
		token.Token.Value != "cf-secret" || token.TokenID != "token-id" || token.Notes.Value != "Opens every account" {
		t.Errorf("the Cloudflare token wasn't saved as it was entered: %+v", token)
	}
	client.AssertDatabaseMissing("cloudflare_tokens", db.Values{"token": "cf-secret"})
	client.AssertDatabaseMissing("cloudflare_tokens", db.Values{"notes": "Opens every account"})

	client.ActingAs(&user).Get("/vault/cloudflare-tokens").
		AssertInertia("vault/CloudflareTokens").
		AssertProp("cloudflareTokens", []any{map[string]any{"id": token.ID, "name": "Nexudev", "tag": "Production"}}).
		AssertProp("tags", []any{"Production"}).
		AssertDontSee("cf-secret").
		AssertDontSee("token-id")
}

func TestTokensOfAnAccountAreVerifiedThroughTheAccount(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", cloudflareRefusal(http.StatusUnauthorized, "Invalid API Token")).
		Respond(cloudflareAPI+"/accounts/"+labsAccount+"/tokens/verify", cloudflareRefusal(http.StatusNotFound, "Not found")).
		Respond(cloudflareAPI+"/accounts/"+acmeAccount+"/tokens/verify", verifiedToken("account-token-id")).
		Respond(cloudflareAPI+"/accounts?*", cloudflareAccounts(
			map[string]any{"id": labsAccount, "name": "Labs"},
			map[string]any{"id": acmeAccount, "name": "Acme"},
		)).
		PreventStrayRequests()
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/cloudflare-tokens", url.Values{"name": {"Acme"}, "token": {"account-secret"}}).
		AssertRedirect("/vault/cloudflare-tokens")

	token, err := model.Query[models.CloudflareToken]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.TokenID != "account-token-id" {
		t.Errorf("the token was saved with the ID %q, want the one its account gave", token.TokenID)
	}
}

func TestCloudflareTokensAreChecked(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.HasHeader("Authorization", "Bearer disabled") {
				return cloudflareResult(map[string]any{"id": "disabled-id", "status": "disabled"})
			}

			return cloudflareRefusal(http.StatusUnauthorized, "Invalid API Token")
		})).
		Respond(cloudflareAPI+"/accounts?*", cloudflareRefusal(http.StatusUnauthorized, "Invalid API Token")).
		PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Post("/vault/cloudflare-tokens", url.Values{}).
		AssertInvalid("name", "token")
	browser.Post("/vault/cloudflare-tokens", url.Values{"name": {"Nexudev"}, "token": {"wrong"}}).
		AssertInvalidMessage("token", "Cloudflare didn't take the token: Invalid API Token.")
	browser.Post("/vault/cloudflare-tokens", url.Values{"name": {"Nexudev"}, "token": {"disabled"}}).
		AssertInvalidMessage("token", "Cloudflare didn't take the token: The token is disabled.")
	browser.Post("/vault/cloudflare-tokens", url.Values{"name": {"Nexudev"}, "token": {"wrong"}, "account_id": {"acme"}}).
		AssertInvalidMessage("account_id", "An account ID has 32 letters and digits")
	client.AssertDatabaseCount("cloudflare_tokens", 0)
}

func TestOpeningACloudflareTokenNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := client.Create(factories.CloudflareToken.For("user", &user), func(c *models.CloudflareToken) {
		c.Name = "Nexudev"
		c.Token = crypt.NewEncrypted("cf-secret")
		c.Notes = new(crypt.NewEncrypted("Opens every account"))
	})
	path := client.Route("cloudflare-tokens.show", "token", token.ID)
	browser := client.ActingAs(&user).From(path)

	browser.Get(path).
		AssertInertia("vault/Locked").
		AssertProp("heading", "Nexudev").
		AssertDontSee("cf-secret").
		AssertDontSee("Opens every account")

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()
	browser.Get(path).
		AssertInertia("vault/CloudflareToken").
		AssertProp("cloudflareToken.name", "Nexudev").
		AssertProp("cloudflareToken.token", "cf-secret").
		AssertProp("cloudflareToken.notes", "Opens every account").
		AssertDontSee(token.TokenID).
		AssertHeaderContains("Cache-Control", "no-store")

	client.Travel(15 * time.Minute)
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestUsersCanChangeAndDeleteACloudflareToken(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", verifiedToken("new-token-id")).
		PreventStrayRequests()
	user := client.Create(factories.User)
	token := client.Create(factories.CloudflareToken.For("user", &user), func(c *models.CloudflareToken) {
		c.Token = crypt.NewEncrypted("cf-secret")
		c.TokenID = "token-id"
	})
	path := client.Route("cloudflare-tokens.show", "token", token.ID)
	browser := unlockedBrowser(client, &user, path)

	browser.Patch(path, url.Values{"name": {"Renamed"}, "tag": {"Clients"}, "token": {"cf-secret"}}).
		AssertRedirect(path).
		AssertFlash("toast", "Cloudflare token saved")
	cloudflare.AssertNothingSent()
	if err := model.Refresh(client.Context(), &token); err != nil {
		t.Fatal(err)
	}
	if token.Name != "Renamed" || *token.Tag != "Clients" || token.TokenID != "token-id" || token.Notes != nil {
		t.Errorf("the Cloudflare token wasn't changed: %+v", token)
	}

	browser.Patch(path, url.Values{"name": {"Renamed"}, "token": {"rolled-secret"}}).AssertRedirect(path)
	cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Authorization", "Bearer rolled-secret")
	})
	if err := model.Refresh(client.Context(), &token); err != nil {
		t.Fatal(err)
	}
	if token.Token.Value != "rolled-secret" || token.TokenID != "new-token-id" || token.Tag != nil {
		t.Errorf("the rolled token wasn't saved with its new ID: %+v", token)
	}

	browser.Delete(path).AssertRedirect("/vault/cloudflare-tokens").AssertFlash("toast", "Cloudflare token deleted")
	client.AssertModelMissing(&token)
}

func TestALockedVaultKeepsItsCloudflareTokensAsTheyAre(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)
	token := client.Create(factories.CloudflareToken.For("user", &user), func(c *models.CloudflareToken) {
		c.Token = crypt.NewEncrypted("cf-secret")
	})
	path := client.Route("cloudflare-tokens.show", "token", token.ID)
	browser := client.ActingAs(&user).From(path)

	browser.Patch(path, url.Values{"name": {"Stolen"}, "token": {"stolen"}}).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this Cloudflare token.")
	browser.Delete(path).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this Cloudflare token.")
	cloudflare.AssertNothingSent()

	if err := model.Refresh(client.Context(), &token); err != nil {
		t.Fatal(err)
	}
	if token.Token.Value != "cf-secret" || token.Name == "Stolen" {
		t.Errorf("the Cloudflare token changed while the vault was locked: %+v", token)
	}
}

func TestUsersCannotReachTheCloudflareTokensOfOthers(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	token := client.Create(factories.CloudflareToken.For("user", &owner))
	path := client.Route("cloudflare-tokens.show", "token", token.ID)
	browser := client.ActingAs(&stranger)

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertValid()
	browser.Get("/vault/cloudflare-tokens").AssertProp("cloudflareTokens", []any{})
	browser.Get(path).AssertNotFound()
	browser.Patch(path, url.Values{"name": {"Stolen"}, "token": {"stolen"}}).AssertNotFound()
	browser.Delete(path).AssertNotFound()
	browser.Get(cloudflareBucketURL(token.ID, acmeAccount, "backups")).AssertNotFound()
	browser.Get(cloudflareBucketURL(token.ID, acmeAccount, "backups") + "/metrics").AssertNotFound()
	client.AssertModelExists(&token)
}

func TestUsersCanTestACloudflareTokenBeforeSavingIt(t *testing.T) {
	analytics := httpclienttest.JSON(map[string]any{
		"data":   map[string]any{"viewer": map[string]any{"accounts": []any{map[string]any{}}}},
		"errors": nil,
	})
	noAnalytics := httpclienttest.JSON(map[string]any{
		"data": nil, "errors": []any{map[string]any{"message": "not authorized for that account"}},
	})
	invalid := cloudflareRefusal(http.StatusUnauthorized, "Invalid API Token")
	acme := map[string]any{"id": acmeAccount, "name": "Acme"}
	labs := map[string]any{"id": labsAccount, "name": "Labs"}

	for name, test := range map[string]struct {
		verified  httpclienttest.Answer
		accounts  httpclienttest.Answer
		buckets   httpclienttest.Answer
		graphql   httpclienttest.Answer
		connected bool
		message   string
	}{
		"one account": {
			verifiedToken("token-id"), cloudflareAccounts(acme), r2Buckets([]string{"backups", "photos"}), analytics,
			true, "Connected. The token opens Acme, with 2 buckets.",
		},
		"several accounts": {
			verifiedToken("token-id"), cloudflareAccounts(acme, labs), r2Buckets([]string{"backups"}), analytics,
			true, "Connected. The token opens 2 accounts (Acme, Labs), with 2 buckets.",
		},
		"without analytics": {
			verifiedToken("token-id"), cloudflareAccounts(acme), r2Buckets([]string{"backups"}), noAnalytics,
			true, "Connected. The token opens Acme, with 1 bucket. It can't read metrics: add Account Analytics Read to it.",
		},
		"without accounts": {
			verifiedToken("token-id"), cloudflareAccounts(), r2Buckets(nil), analytics,
			true, "Connected, but the token opens no accounts.",
		},
		"without R2": {
			verifiedToken("token-id"), cloudflareAccounts(acme),
			cloudflareRefusal(http.StatusForbidden, "Unauthorized to access requested resource"), analytics,
			false, "The token opens Acme, but can't list its buckets: Unauthorized to access requested resource. " +
				"It needs Workers R2 Storage Read or Write.",
		},
		"refused": {
			invalid, invalid, invalid, analytics,
			false, "Cloudflare refused the token: Invalid API Token.",
		},
		"unreachable": {
			httpclienttest.FailedConnection(), httpclienttest.FailedConnection(), httpclienttest.FailedConnection(), analytics,
			false, "Cloudflare can't be reached.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			cloudflare := httpclienttest.New(client).
				Respond(cloudflareAPI+"/user/tokens/verify", test.verified).
				Respond(cloudflareAPI+"/accounts?*", test.accounts).
				Respond(cloudflareAPI+"/accounts/*/r2/buckets?*", test.buckets).
				Respond(cloudflareAPI+"/graphql", test.graphql).
				PreventStrayRequests()
			user := client.Create(factories.User)

			client.ActingAs(&user).PostJSON("/vault/cloudflare-tokens/connection", map[string]any{"token": "cf-secret"}).
				AssertOK().
				AssertJSONPath("connected", test.connected).
				AssertJSONPath("message", test.message)
			cloudflare.AssertNotSent(func(req *httpclienttest.Request) bool {
				return !req.HasHeader("Authorization", "Bearer cf-secret")
			})
			client.AssertDatabaseCount("cloudflare_tokens", 0)
		})
	}
}

func TestTestingACloudflareTokenNeedsTheToken(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/vault/cloudflare-tokens/connection", map[string]any{"token": ""}).
		AssertInvalid("token")
	cloudflare.AssertNothingSent()
}

func TestATokenGivenAnAccountOpensOnlyThatAccount(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", cloudflareRefusal(http.StatusUnauthorized, "Invalid API Token")).
		Respond(cloudflareAPI+"/accounts/"+acmeAccount+"/tokens/verify", verifiedToken("account-token-id")).
		Respond(cloudflareAPI+"/accounts/"+acmeAccount+"/r2/buckets?*", r2Buckets([]string{"backups"})).
		PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.Post("/vault/cloudflare-tokens", url.Values{
		"name": {"Acme R2"}, "token": {"account-secret"}, "account_id": {strings.ToUpper(acmeAccount)},
	}).AssertRedirect("/vault/cloudflare-tokens")

	token, err := model.Query[models.CloudflareToken]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.AccountID == nil || *token.AccountID != acmeAccount || token.TokenID != "account-token-id" {
		t.Errorf("the token wasn't saved with its account: %+v", token)
	}

	backups := cloudflareBucketURL(token.ID, acmeAccount, "backups")
	browser.Get("/buckets").AssertRedirect(backups)
	browser.Get(backups).LoadDeferredProps().AssertProp("buckets", []any{map[string]any{
		"ref": "cloudflare-" + fmt.Sprint(token.ID) + "-" + acmeAccount, "name": "Acme R2", "tag": "Acme R2",
		"buckets": []any{"backups"}, "problem": "",
	}})
	cloudflare.AssertNotSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, cloudflareAPI+"/accounts?")
	})

	unlockedBrowser(client, &user, backups).Get(cloudflareBucketURL(token.ID, labsAccount, "backups")).AssertNotFound()
}

func TestTestingATokenWithAnAccountIDTriesOnlyThatAccount(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond(cloudflareAPI+"/user/tokens/verify", verifiedToken("token-id")).
		Respond(cloudflareAPI+"/accounts/"+acmeAccount+"/r2/buckets?*", r2Buckets([]string{"backups"})).
		Respond(cloudflareAPI+"/graphql", httpclienttest.JSON(map[string]any{
			"data": map[string]any{"viewer": map[string]any{"accounts": []any{map[string]any{}}}}, "errors": nil,
		})).
		PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.PostJSON("/vault/cloudflare-tokens/connection", map[string]any{"token": "cf-secret", "account_id": acmeAccount}).
		AssertJSONPath("connected", true).
		AssertJSONPath("message", "Connected. The token opens the account "+acmeAccount+", with 1 bucket.")
	browser.PostJSON("/vault/cloudflare-tokens/connection", map[string]any{"token": "cf-secret", "account_id": "acme"}).
		AssertInvalid("account_id")
}
