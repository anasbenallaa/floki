package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// nexudevToken is a Cloudflare token that opens the accounts of Acme and Labs.
func nexudevToken(client *laraveltest.Client, user *models.User) models.CloudflareToken {
	return client.Create(factories.CloudflareToken.For("user", user), func(c *models.CloudflareToken) {
		c.Name = "Nexudev"
		c.Token = crypt.NewEncrypted("cf-secret")
		c.TokenID = "token-id"
	})
}

func cloudflareBucketURL(token int64, account, bucket string) string {
	return fmt.Sprintf("/buckets/cloudflare-%d-%s/%s", token, account, bucket)
}

// isSignedWithTheToken is whether R2 got a request signed with the ID of the Cloudflare token as its access key.
func isSignedWithTheToken(req *httpclienttest.Request) bool {
	return strings.HasPrefix(req.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=token-id/")
}

func TestTheSidebarListsTheBucketsOfEveryAccountOfACloudflareToken(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond(cloudflareAPI+"/accounts?*", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.HasHeader("Authorization", "Bearer revoked") {
				return cloudflareRefusal(http.StatusUnauthorized, "Invalid API Token")
			}

			return cloudflareAccounts(
				map[string]any{"id": acmeAccount, "name": "Acme"},
				map[string]any{"id": labsAccount, "name": "Labs"},
			)
		})).
		Respond(cloudflareAPI+"/accounts/"+acmeAccount+"/r2/buckets?*", r2Buckets([]string{"backups", "photos"}, "archive")).
		Respond(cloudflareAPI+"/accounts/"+labsAccount+"/r2/buckets?*",
			cloudflareRefusal(http.StatusForbidden, "Unauthorized to access requested resource")).
		PreventStrayRequests()
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	nexudev := nexudevToken(client, &user)
	revoked := client.Create(factories.CloudflareToken.For("user", &user), func(c *models.CloudflareToken) {
		c.Name = "Old"
		c.Tag = new("Clients")
		c.Token = crypt.NewEncrypted("revoked")
	})
	client.Create(factories.CloudflareToken.For("user", &stranger))

	client.ActingAs(&user).Get("/buckets").AssertRedirect(cloudflareBucketURL(nexudev.ID, acmeAccount, "backups"))

	client.ActingAs(&user).Get(cloudflareBucketURL(nexudev.ID, acmeAccount, "backups")).
		AssertInertia("vault/Locked").
		AssertDeferred("buckets").
		LoadDeferredProps().
		AssertProp("buckets", []any{
			map[string]any{
				"ref": "cloudflare-" + fmt.Sprint(nexudev.ID) + "-" + acmeAccount, "name": "Acme", "tag": "Acme",
				"buckets": []any{"backups", "photos"}, "problem": "",
			},
			map[string]any{
				"ref": "cloudflare-" + fmt.Sprint(nexudev.ID) + "-" + acmeAccount + "-eu", "name": "Acme", "tag": "Acme",
				"buckets": []any{"archive"}, "problem": "",
			},
			map[string]any{
				"ref": "cloudflare-" + fmt.Sprint(nexudev.ID) + "-" + labsAccount, "name": "Labs", "tag": "Labs",
				"buckets": []any{}, "problem": "Unauthorized to access requested resource.",
			},
			map[string]any{
				"ref": "cloudflare-" + fmt.Sprint(revoked.ID), "name": "Old", "tag": "Clients",
				"buckets": []any{}, "problem": "Invalid API Token.",
			},
		})
	cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, cloudflareAPI+"/accounts/"+acmeAccount+"/r2/buckets?") &&
			req.HasHeader("cf-r2-jurisdiction", "default") && req.HasHeader("Authorization", "Bearer cf-secret")
	})
	cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, cloudflareAPI+"/accounts/"+acmeAccount+"/r2/buckets?") &&
			req.HasHeader("cf-r2-jurisdiction", "eu")
	})
}

func TestTheBucketsOfACloudflareTokenOpenWithTheToken(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("https://"+acmeAccount+".r2.cloudflarestorage.com/backups?*", httpclienttest.Text(photosFolder)).
		Respond("https://"+acmeAccount+".eu.r2.cloudflarestorage.com/archive?*", httpclienttest.Text(emptyFolder)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	token := nexudevToken(client, &user)
	path := cloudflareBucketURL(token.ID, acmeAccount, "backups")
	browser := unlockedBrowser(client, &user, path)

	browser.Get(path+"?folder=photos").
		AssertInertia("buckets/Show").
		AssertProp("storage", map[string]any{
			"ref": fmt.Sprintf("cloudflare-%d-%s", token.ID, acmeAccount), "name": "Nexudev", "hasMetrics": true,
		}).
		AssertProp("bucket", "backups").
		AssertProp("listing.data.1.name", "cat.jpg").
		AssertDontSee("cf-secret")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, "https://"+acmeAccount+".r2.cloudflarestorage.com/backups?") &&
			isSignedWithTheToken(req)
	})

	browser.Get(fmt.Sprintf("/buckets/cloudflare-%d-%s-eu/archive", token.ID, acmeAccount)).
		AssertInertia("buckets/Show").
		AssertProp("problem", "")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, "https://"+acmeAccount+".eu.r2.cloudflarestorage.com/archive?") &&
			isSignedWithTheToken(req)
	})

	browser.Get(fmt.Sprintf("/buckets/cloudflare-%d-not-an-account/backups", token.ID)).AssertNotFound()
	browser.Get(fmt.Sprintf("/buckets/cloudflare-%d-%s-us/backups", token.ID, acmeAccount)).AssertNotFound()
}

// r2Usage answers what R2 recorded about a bucket, as Cloudflare's GraphQL API does.
func r2Usage(storage, operations, transfers []any) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{
		"data": map[string]any{"viewer": map[string]any{"accounts": []any{map[string]any{
			"storage": storage, "operations": operations, "transfers": transfers,
		}}}},
		"errors": nil,
	})
}

func stored(at string, size, objects int64) map[string]any {
	return map[string]any{
		"max":        map[string]any{"payloadSize": size, "objectCount": objects},
		"dimensions": map[string]any{"time": at},
	}
}

func operated(at, action string, status int, requests int64) map[string]any {
	return map[string]any{
		"sum":        map[string]any{"requests": requests},
		"dimensions": map[string]any{"time": at, "actionType": action, "responseStatusCode": status},
	}
}

func TestMetricsShowWhatCloudflareRecordedAboutABucket(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond(cloudflareAPI+"/graphql", r2Usage(
			[]any{
				stored("2026-12-07T09:00:00Z", 1000, 10),
				stored("2026-12-07T10:00:00Z", 2000, 12),
			},
			[]any{
				operated("2026-12-07T10:00:00Z", "PutObject", 200, 5),
				operated("2026-12-07T10:00:00Z", "ListObjects", 403, 3),
				operated("2026-12-07T10:00:00Z", "GetObject", 200, 7),
				operated("2026-12-07T09:00:00Z", "GetObject", 404, 2),
				operated("2026-12-07T10:00:00Z", "DeleteObject", 204, 1),
				// Cloudflare may answer with an hour before the day that was asked for...
				operated("2026-12-06T10:00:00Z", "GetObject", 200, 9),
			},
			[]any{map[string]any{
				"sum":        map[string]any{"bytesDownload": 4096, "bytesUpload": 100},
				"dimensions": map[string]any{"time": "2026-12-07T10:00:00Z"},
			}},
		)).
		Respond(cloudflareAPI+"/accounts?*", cloudflareAccounts()).
		Respond("https://"+acmeAccount+".r2.cloudflarestorage.com/backups?*", httpclienttest.Text(photosFolder)).
		PreventStrayRequests()
	client.TravelTo(time.Date(2026, 12, 7, 10, 30, 0, 0, time.UTC))
	user := client.Create(factories.User)
	token := nexudevToken(client, &user)
	path := cloudflareBucketURL(token.ID, acmeAccount, "backups")
	period := "?period=day"

	client.ActingAs(&user).Get(path+period).
		AssertInertia("vault/Locked").
		AssertProp("heading", "backups")
	cloudflare.AssertNothingSent()

	unlockedBrowser(client, &user, path).Get(path+period).
		AssertInertia("buckets/Show").
		AssertProp("storage.hasMetrics", true).
		AssertProp("bucket", "backups").
		AssertProp("period", "day").
		AssertProp("listing.data.0.name", "photos/2026").
		AssertDeferred("metrics", "buckets").
		LoadDeferredGroups("default").
		AssertProp("metrics.partLength", 3600).
		AssertProp("metrics.parts.0.startsAt", "2026-12-06T11:00:00Z").
		AssertProp("metrics.parts.22", map[string]any{
			"startsAt": "2026-12-07T09:00:00Z", "storage": 1000, "objects": 10,
			"classA": 0, "classB": 2, "errors": 2, "retrieved": 0,
		}).
		AssertProp("metrics.parts.23", map[string]any{
			"startsAt": "2026-12-07T10:00:00Z", "storage": 2000, "objects": 12,
			"classA": 8, "classB": 7, "errors": 3, "retrieved": 4096,
		}).
		AssertProp("metrics.parts.21.storage", nil).
		AssertProp("metrics.storage", 2000).
		AssertProp("metrics.objects", 12).
		AssertProp("metrics.classA", 8).
		AssertProp("metrics.classB", 9).
		AssertProp("metrics.errors", 5).
		AssertProp("metrics.retrieved", 4096).
		AssertProp("metrics.byStatus", []any{
			map[string]any{"status": 403, "requests": 3},
			map[string]any{"status": 404, "requests": 2},
		}).
		AssertProp("metrics.problem", "")
	cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
		body := req.Data()
		variables, _ := body["variables"].(map[string]any)
		query, _ := body["query"].(string)

		return req.Method == http.MethodPost && req.HasHeader("Authorization", "Bearer cf-secret") &&
			strings.Contains(query, "time: datetimeHour") &&
			variables["account"] == acmeAccount && variables["bucket"] == "backups" &&
			variables["from"] == "2026-12-06T11:00:00Z" && variables["to"] == "2026-12-07T11:00:00Z"
	})
}

func TestMetricsAreOfAMonthByDayUnlessAskedOtherwise(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond(cloudflareAPI+"/graphql", r2Usage([]any{stored("2026-12-01", 5000, 40)}, []any{}, []any{})).
		Respond(cloudflareAPI+"/accounts?*", cloudflareAccounts()).
		Respond("https://"+acmeAccount+".eu.r2.cloudflarestorage.com/archive?*", httpclienttest.Text(emptyFolder)).
		PreventStrayRequests()
	client.TravelTo(time.Date(2026, 12, 7, 10, 30, 0, 0, time.UTC))
	user := client.Create(factories.User)
	token := nexudevToken(client, &user)
	path := fmt.Sprintf("/buckets/cloudflare-%d-%s-eu/archive", token.ID, acmeAccount)

	// A month is what a bucket shows until the user picks another period.
	unlockedBrowser(client, &user, path).Get(path).
		AssertProp("period", "month").
		LoadDeferredProps().
		AssertProp("metrics.partLength", 86400).
		AssertProp("metrics.parts.0.startsAt", "2026-11-08T00:00:00Z").
		AssertProp("metrics.parts.23.storage", 5000).
		AssertProp("metrics.storage", 5000).
		AssertProp("metrics.objects", 40)
	cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
		body := req.Data()
		variables, _ := body["variables"].(map[string]any)
		query, _ := body["query"].(string)

		return strings.Contains(query, "time: date ") && variables["bucket"] == "eu_archive" &&
			variables["from"] == "2026-11-08T00:00:00Z" && variables["to"] == "2026-12-08T00:00:00Z"
	})
}

func TestMetricsSayWhyCloudflareGaveNone(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond(cloudflareAPI+"/graphql", httpclienttest.JSON(map[string]any{
			"data": nil, "errors": []any{map[string]any{"message": "not authorized for that account"}},
		})).
		Respond(cloudflareAPI+"/accounts?*", cloudflareAccounts()).
		Respond("https://"+acmeAccount+".r2.cloudflarestorage.com/backups?*", httpclienttest.Text(emptyFolder)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	token := nexudevToken(client, &user)
	path := cloudflareBucketURL(token.ID, acmeAccount, "backups")

	unlockedBrowser(client, &user, path).Get(path+"?period=week").
		AssertProp("period", "week").
		LoadDeferredGroups("default").
		AssertProp("metrics.partLength", 6*3600).
		AssertProp("metrics.problem",
			"Cloudflare didn't give the metrics: not authorized for that account. The token needs Account Analytics Read.").
		AssertProp("metrics.storage", nil).
		AssertProp("metrics.byStatus", []any{})
}

func TestTheBucketsOfStorageKeysHaveNoMetrics(t *testing.T) {
	client := tests.New(t)
	cloudflare := httpclienttest.New(client).
		Respond("https://account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(emptyFolder)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	path := fmt.Sprintf("/buckets/%d/backups", key.ID)

	unlockedBrowser(client, &user, path).Get(path).
		AssertInertia("buckets/Show").
		AssertProp("storage.hasMetrics", false).
		AssertProp("metrics", nil)
	cloudflare.AssertNotSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, cloudflareAPI)
	})
}

func TestTheOldAddressOfTheMetricsOpensTheBucket(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)
	token := nexudevToken(client, &user)
	path := cloudflareBucketURL(token.ID, acmeAccount, "backups")

	client.ActingAs(&user).Get(path + "/metrics").AssertRedirect(path)
	client.ActingAs(&user).Get(path + "/metrics?period=week").AssertRedirect(path + "?period=week")
}
