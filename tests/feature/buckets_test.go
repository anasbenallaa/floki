package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	bucketList = `<?xml version="1.0" encoding="UTF-8"?>
<ListAllMyBucketsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
	<Buckets>
		<Bucket><Name>photos</Name><CreationDate>2026-01-01T00:00:00.000Z</CreationDate></Bucket>
		<Bucket><Name>Archive</Name><CreationDate>2026-01-01T00:00:00.000Z</CreationDate></Bucket>
	</Buckets>
</ListAllMyBucketsResult>`

	photosFolder = `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
	<Name>backups</Name>
	<Prefix>photos/</Prefix>
	<Contents><Key>photos/</Key><Size>0</Size><LastModified>2026-12-01T10:00:00.000Z</LastModified></Contents>
	<Contents><Key>photos/cat.jpg</Key><Size>2048</Size><LastModified>2026-12-02T08:30:00.000Z</LastModified></Contents>
	<CommonPrefixes><Prefix>photos/2026/</Prefix></CommonPrefixes>
	<CommonPrefixes><Prefix>photos/dogs/</Prefix></CommonPrefixes>
	<IsTruncated>true</IsTruncated>
	<NextContinuationToken>page-2</NextContinuationToken>
</ListBucketResult>`

	lastPhotos = `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
	<Contents><Key>photos/zebra.jpg</Key><Size>512</Size><LastModified>2026-12-03T09:00:00.000Z</LastModified></Contents>
	<IsTruncated>false</IsTruncated>
</ListBucketResult>`

	emptyFolder = `<ListBucketResult><IsTruncated>false</IsTruncated></ListBucketResult>`

	accessDenied = `<?xml version="1.0" encoding="UTF-8"?>
<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>`
)

// bucketKey is a storage key for the backups bucket on Cloudflare R2.
func bucketKey(client *laraveltest.Client, user *models.User) models.StorageKey {
	return client.Create(factories.StorageKey.For(user, "user"), func(k *models.StorageKey) {
		k.Name = "Backups"
		k.Endpoint = new("https://account.r2.cloudflarestorage.com")
		k.Bucket = new("backups")
		k.AccessKeyID = crypt.NewEncrypted("key-id")
		k.SecretAccessKey = crypt.NewEncrypted("top-secret")
	})
}

func unlockedBrowser(client *laraveltest.Client, user *models.User, page string) *laraveltest.Client {
	browser := client.ActingAs(user).From(localPath(page))
	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()

	return browser
}

func isSigned(req *httpclienttest.Request) bool {
	return strings.HasPrefix(req.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=key-id/") &&
		req.Header.Get("X-Amz-Date") != ""
}

func TestBucketsOpenTheFirstBucket(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("https://account.r2.cloudflarestorage.com/", httpclienttest.Text(bucketList)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	bucketKey(client, &user)
	account := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.Name = "Account"
		k.Tag = new("Nexudev Staging")
		k.Endpoint = new("https://account.r2.cloudflarestorage.com")
		k.Bucket = nil
	})

	client.ActingAs(&user).Get("/buckets").AssertRedirect(fmt.Sprintf("/buckets/%d/Archive", account.ID))
}

func TestBucketsSayWhyNoBucketOpens(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("https://refused.example.com/", httpclienttest.Text(accessDenied).WithStatus(http.StatusForbidden)).
		PreventStrayRequests()
	user, newcomer := client.Create(factories.User), client.Create(factories.User)
	refused := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.Name = "Old"
		k.Endpoint = new("https://refused.example.com")
		k.Bucket = nil
	})

	client.ActingAs(&user).Get("/buckets").
		AssertInertia("buckets/Index").
		AssertProp("buckets", []any{
			map[string]any{"ref": strconv.FormatInt(refused.ID, 10), "name": "Old", "tag": nil, "buckets": []any{}, "problem": "Access Denied"},
		})
	client.ActingAs(&newcomer).Get("/buckets").
		AssertInertia("buckets/Index").
		AssertProp("buckets", []any{})
}

func TestTheSidebarListsTheBucketsOfEveryStorageKey(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("https://account.r2.cloudflarestorage.com/", httpclienttest.Text(bucketList)).
		Respond("https://refused.example.com/", httpclienttest.Text(accessDenied).WithStatus(http.StatusForbidden)).
		PreventStrayRequests()
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	backups := bucketKey(client, &user)
	account := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.Name = "Account"
		k.Tag = new("Nexudev Staging")
		k.Endpoint = new("https://account.r2.cloudflarestorage.com")
		k.Bucket = nil
		k.AccessKeyID = crypt.NewEncrypted("key-id")
	})
	refused := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.Name = "Old"
		k.Endpoint = new("https://refused.example.com")
		k.Bucket = nil
	})
	client.Create(factories.StorageKey.For(&stranger, "user"))

	page := client.ActingAs(&user).Get(fmt.Sprintf("/buckets/%d/backups", backups.ID)).
		AssertInertia("vault/Locked").
		AssertDeferred("buckets")
	storage.AssertNothingSent()

	page.LoadDeferredProps().AssertProp("buckets", []any{
		map[string]any{
			"ref": strconv.FormatInt(account.ID, 10), "name": "Account", "tag": "Nexudev Staging", "buckets": []any{"Archive", "photos"}, "problem": "",
		},
		map[string]any{"ref": strconv.FormatInt(backups.ID, 10), "name": "Backups", "tag": nil, "buckets": []any{"backups"}, "problem": ""},
		map[string]any{"ref": strconv.FormatInt(refused.ID, 10), "name": "Old", "tag": nil, "buckets": []any{}, "problem": "Access Denied"},
	})
	storage.AssertSentCount(2)
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://account.r2.cloudflarestorage.com/" && isSigned(req)
	})
}

func TestBrowsingABucketNeedsTheVaultUnlocked(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(photosFolder)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	path := fmt.Sprintf("/buckets/%d/backups", key.ID)
	browser := client.ActingAs(&user).From(path)

	browser.Get(path).
		AssertInertia("vault/Locked").
		AssertProp("heading", "backups").
		AssertDeferred("buckets")
	storage.AssertNothingSent()

	unlockedBrowser(client, &user, path).Get(path+"?folder=photos/").
		AssertInertia("buckets/Show").
		AssertProp("storage", map[string]any{"ref": strconv.FormatInt(key.ID, 10), "name": "Backups", "hasMetrics": false}).
		AssertProp("bucket", "backups").
		AssertProp("folder", "photos").
		AssertProp("problem", "").
		AssertProp("listing", map[string]any{"data": []any{
			map[string]any{"name": "2026", "path": "photos/2026", "is_folder": true, "size": 0},
			map[string]any{
				"name": "cat.jpg", "path": "photos/cat.jpg", "is_folder": false,
				"size": 2048, "last_modified": "2026-12-02T08:30:00Z",
			},
			map[string]any{"name": "dogs", "path": "photos/dogs", "is_folder": true, "size": 0},
		}}).
		AssertDontSee("top-secret")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		query := parseQuery(t, req.URL)

		return req.Method == http.MethodGet && isSigned(req) &&
			query.Get("list-type") == "2" && query.Get("delimiter") == "/" && query.Get("prefix") == "photos/" &&
			query.Get("max-keys") == "50"
	})

	client.Travel(15 * time.Minute)
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestLongFoldersLoadTheirNextPageAsTheUserScrolls(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("continuation-token=page-2*", httpclienttest.Text(lastPhotos)).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(photosFolder)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	path := fmt.Sprintf("/buckets/%d/backups", key.ID)
	browser := unlockedBrowser(client, &user, path)

	browser.Get(path+"?folder=photos").AssertInertia("buckets/Show").
		ReloadOnly("listing").
		AssertJSONPath("scrollProps.listing.pageName", "after").
		AssertJSONPath("scrollProps.listing.nextPage", "page-2")

	browser.Get(path+"?folder=photos&after=page-2").AssertInertia("buckets/Show").
		ReloadOnly("listing").
		AssertProp("listing.data", []any{map[string]any{
			"name": "zebra.jpg", "path": "photos/zebra.jpg", "is_folder": false,
			"size": 512, "last_modified": "2026-12-03T09:00:00Z",
		}}).
		AssertPropMissing("bucket").
		AssertJSONPath("mergeProps", []any{"listing.data"}).
		AssertJSONPath("scrollProps.listing.currentPage", "page-2").
		AssertJSONPath("scrollProps.listing.nextPage", nil)
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return parseQuery(t, req.URL).Get("continuation-token") == "page-2"
	})
}

func TestABucketThatRefusesTheKeySaysWhy(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*",
			httpclienttest.Text(accessDenied).WithStatus(http.StatusForbidden)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	path := fmt.Sprintf("/buckets/%d/backups", key.ID)

	unlockedBrowser(client, &user, path).Get(path).
		AssertInertia("buckets/Show").
		AssertProp("problem", "Access Denied")
}

func TestUsersCanUploadFilesToAFolder(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(emptyFolder)).
		Respond("account.r2.cloudflarestorage.com/backups/*", httpclienttest.Status(http.StatusOK)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	page := fmt.Sprintf("/buckets/%d/backups?folder=photos", key.ID)

	unlockedBrowser(client, &user, page).
		Upload(fmt.Sprintf("/buckets/%d/backups/files", key.ID), url.Values{"folder": {"photos"}},
			webtest.File{Field: "files[0]", Name: "cat.jpg", Content: []byte("a cat")},
			webtest.File{Field: "files[1]", Name: "dog notes.txt", Content: []byte("a dog")},
		).
		AssertRedirect(page).
		AssertFlash("toast", "2 files uploaded")

	uploads := 0
	for _, req := range storage.Sent() {
		if req.Method == http.MethodPut {
			uploads++
		}
	}
	if uploads != 2 {
		t.Errorf("%d files were sent to the bucket, not 2", uploads)
	}
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPut && isSigned(req) &&
			req.URL == "https://account.r2.cloudflarestorage.com/backups/photos/cat.jpg" &&
			string(req.Body) == "a cat"
	})
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPut &&
			req.URL == "https://account.r2.cloudflarestorage.com/backups/photos/dog%20notes.txt" &&
			string(req.Body) == "a dog"
	})
}

func TestFilesNeedANameThatStaysInTheFolder(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	page := fmt.Sprintf("/buckets/%d/backups", key.ID)

	unlockedBrowser(client, &user, page).
		Upload(page+"/files", nil, webtest.File{Field: "files[0]", Name: "..", Content: []byte("a cat")}).
		AssertInvalid("files.0")
	storage.AssertNothingSent()
}

func TestUploadsThatTheStorageRefusesSayWhy(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(emptyFolder)).
		Respond("account.r2.cloudflarestorage.com/backups/*",
			httpclienttest.Text(accessDenied).WithStatus(http.StatusForbidden)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	page := fmt.Sprintf("/buckets/%d/backups", key.ID)

	unlockedBrowser(client, &user, page).
		Upload(page+"/files", nil, webtest.File{Field: "files[0]", Name: "cat.jpg", Content: []byte("a cat")}).
		AssertRedirect(page).
		AssertFlash("toast", "cat.jpg wasn't uploaded: Access Denied")
}

func TestUsersCanMakeAndDeleteFolders(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*list-type*", httpclienttest.Text(`<ListBucketResult>
			<Contents><Key>photos/2026/</Key></Contents>
			<Contents><Key>photos/2026/beach &amp; sea.jpg</Key></Contents>
			<IsTruncated>false</IsTruncated>
		</ListBucketResult>`)).
		Respond("account.r2.cloudflarestorage.com/backups?delete*", httpclienttest.Text(`<DeleteResult/>`)).
		Respond("account.r2.cloudflarestorage.com/backups/*", httpclienttest.Status(http.StatusOK)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	bucket := fmt.Sprintf("/buckets/%d/backups", key.ID)
	browser := unlockedBrowser(client, &user, bucket+"?folder=photos")

	browser.Post(bucket+"/folders", url.Values{"folder": {"photos"}, "name": {"2026"}}).
		AssertRedirect(bucket+"?folder=photos%2F2026").
		AssertFlash("toast", "Folder made")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPut && isSigned(req) &&
			req.URL == "https://account.r2.cloudflarestorage.com/backups/photos/2026/" && len(req.Body) == 0
	})

	browser.Delete(bucket+"/folders?path=photos/2026").
		AssertRedirect(bucket+"?folder=photos").
		AssertFlash("toast", "Folder deleted")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return parseQuery(t, req.URL).Get("prefix") == "photos/2026/" && !parseQuery(t, req.URL).Has("delimiter")
	})
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && isSigned(req) && req.Header.Get("Content-MD5") != "" &&
			strings.Contains(string(req.Body), "<Key>photos/2026/</Key>") &&
			strings.Contains(string(req.Body), "<Key>photos/2026/beach &amp; sea.jpg</Key>")
	})
}

func TestFolderNamesAreChecked(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	bucket := fmt.Sprintf("/buckets/%d/backups", key.ID)
	browser := unlockedBrowser(client, &user, bucket)

	browser.Post(bucket+"/folders", url.Values{"name": {""}}).AssertInvalid("name")
	browser.Post(bucket+"/folders", url.Values{"name": {"a/b"}}).AssertInvalid("name")
	browser.Post(bucket+"/folders", url.Values{"name": {".."}}).AssertInvalid("name")
	storage.AssertNothingSent()
}

func TestUsersCanOpenAndDeleteFiles(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(emptyFolder)).
		Respond("account.r2.cloudflarestorage.com/backups/*", httpclienttest.Status(http.StatusNoContent)).
		PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	bucket := fmt.Sprintf("/buckets/%d/backups", key.ID)
	browser := unlockedBrowser(client, &user, bucket+"?folder=photos")

	opened := browser.Get(bucket + "/files?path=photos/cat.jpg").AssertStatus(http.StatusFound)
	link, err := url.Parse(opened.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if link.Host != "account.r2.cloudflarestorage.com" || link.Path != "/backups/photos/cat.jpg" ||
		!strings.HasPrefix(link.Query().Get("X-Amz-Credential"), "key-id/") ||
		link.Query().Get("X-Amz-Expires") != "3600" || link.Query().Get("X-Amz-Signature") == "" ||
		link.Query().Get("response-content-disposition") != "inline; filename*=UTF-8''cat.jpg" ||
		link.Query().Get("response-content-type") != "image/jpeg" {
		t.Errorf("the file opens with %s", link)
	}
	if strings.Contains(link.String(), "top-secret") {
		t.Error("the link to the file holds the secret of the key")
	}

	saved := browser.Get(bucket + "/files?path=reports/" + url.QueryEscape("May report.pdf") + "&download=1").
		AssertStatus(http.StatusFound)
	query := parseQuery(t, saved.Header.Get("Location"))
	if query.Get("response-content-disposition") != "attachment; filename*=UTF-8''May%20report.pdf" ||
		query.Get("response-content-type") != "application/pdf" {
		t.Errorf("the file downloads with %s", query)
	}

	browser.Delete(bucket+"/files?path=photos/cat.jpg").
		AssertRedirect(bucket+"?folder=photos").
		AssertFlash("toast", "File deleted")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodDelete && isSigned(req) &&
			req.URL == "https://account.r2.cloudflarestorage.com/backups/photos/cat.jpg"
	})
}

func TestPreviewsReadFilesThroughTheApp(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups/scans/lower.stl",
			httpclienttest.Text("solid lower").WithHeader("Content-Type", "text/html")).
		Respond("account.r2.cloudflarestorage.com/backups/scans/gone.stl",
			httpclienttest.Text(`<Error><Code>NoSuchKey</Code></Error>`).WithStatus(http.StatusNotFound)).
		Respond("account.r2.cloudflarestorage.com/backups/scans/refused.stl",
			httpclienttest.Text(accessDenied).WithStatus(http.StatusForbidden)).
		PreventStrayRequests()
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	key := bucketKey(client, &user)
	bucket := fmt.Sprintf("/buckets/%d/backups", key.ID)
	contents := bucket + "/files/contents?path="

	client.ActingAs(&user).From(bucket).WithHeader("Accept", "application/json").Get(contents+"scans/lower.stl").
		AssertStatus(http.StatusLocked).
		AssertJSONPath("message", "Unlock the vault to preview this file.")
	client.ActingAs(&stranger).Get(contents + "scans/lower.stl").AssertNotFound()
	storage.AssertNothingSent()

	browser := unlockedBrowser(client, &user, bucket)
	browser.Get(contents+"scans/lower.stl").
		AssertOK().
		AssertSee("solid lower").
		AssertHeader("Content-Type", "application/octet-stream").
		AssertHeader("Content-Disposition", "attachment").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeaderContains("Cache-Control", "no-store")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet && isSigned(req) &&
			req.URL == "https://account.r2.cloudflarestorage.com/backups/scans/lower.stl"
	})

	browser.WithHeader("Accept", "application/json").Get(contents+"scans/gone.stl").
		AssertNotFound().
		AssertJSONPath("message", "The file isn't in the bucket anymore.")
	browser.WithHeader("Accept", "application/json").Get(contents+"scans/refused.stl").
		AssertStatus(http.StatusBadGateway).
		AssertJSONPath("message", "Access Denied")
}

func TestALockedVaultKeepsBucketsAsTheyAre(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)
	key := bucketKey(client, &user)
	bucket := fmt.Sprintf("/buckets/%d/backups", key.ID)
	browser := client.ActingAs(&user).From(bucket)

	browser.Upload(bucket+"/files", nil, webtest.File{Field: "files[0]", Name: "cat.jpg", Content: []byte("a cat")}).
		AssertRedirect(bucket).
		AssertFlash("toast", "Unlock the vault to change this bucket.")
	browser.Post(bucket+"/folders", url.Values{"name": {"2026"}}).
		AssertFlash("toast", "Unlock the vault to change this bucket.")
	browser.Delete(bucket+"/folders?path=photos").
		AssertFlash("toast", "Unlock the vault to change this bucket.")
	browser.Delete(bucket+"/files?path=photos/cat.jpg").
		AssertFlash("toast", "Unlock the vault to change this bucket.")
	browser.Get(bucket + "/files?path=photos/cat.jpg").AssertRedirect(bucket + "?folder=photos")

	storage.AssertNothingSent()
}

func TestAKeyOpensOnlyItsOwnBucket(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).PreventStrayRequests()
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	key := bucketKey(client, &owner)
	other := fmt.Sprintf("/buckets/%d/other", key.ID)
	bucket := fmt.Sprintf("/buckets/%d/backups", key.ID)

	unlockedBrowser(client, &owner, bucket).Get(other).AssertNotFound()

	browser := unlockedBrowser(client, &stranger, bucket)
	browser.Get(bucket).AssertNotFound()
	browser.Get(bucket + "/files?path=cat.jpg").AssertNotFound()
	browser.Upload(bucket+"/files", nil, webtest.File{Field: "files[0]", Name: "cat.jpg", Content: []byte("a cat")}).
		AssertNotFound()
	browser.Delete(bucket + "/folders?path=photos").AssertNotFound()
	storage.AssertNothingSent()
}

func parseQuery(t *testing.T, link string) url.Values {
	t.Helper()

	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}

	return u.Query()
}
