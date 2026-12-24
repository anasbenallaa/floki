package feature_test

import (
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

func TestUsersCanSaveAStorageKey(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/storage-keys", url.Values{
			"name":              {"Backups"},
			"tag":               {"  Nexudev Staging "},
			"endpoint":          {"https://account.r2.cloudflarestorage.com"},
			"bucket":            {"backups"},
			"access_key_id":     {"key-id"},
			"secret_access_key": {"top-secret"},
			"notes":             {"Read and write"},
		}).
		AssertRedirect("/vault/storage-keys").
		AssertFlash("toast", "Storage key saved")

	key, err := model.Query[models.StorageKey]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if key.UserID != user.ID || *key.Tag != "Nexudev Staging" || key.AccessKeyID.Value != "key-id" ||
		key.SecretAccessKey.Value != "top-secret" || key.Notes.Value != "Read and write" {
		t.Errorf("the storage key wasn't saved as it was entered: %+v", key)
	}
	client.AssertDatabaseMissing("storage_keys", db.Values{"access_key_id": "key-id"})
	client.AssertDatabaseMissing("storage_keys", db.Values{"secret_access_key": "top-secret"})
	client.AssertDatabaseMissing("storage_keys", db.Values{"notes": "Read and write"})

	client.ActingAs(&user).Get("/vault/storage-keys").
		AssertInertia("vault/StorageKeys").
		AssertProp("storageKeys", []any{map[string]any{
			"id":       key.ID,
			"name":     "Backups",
			"tag":      "Nexudev Staging",
			"endpoint": "https://account.r2.cloudflarestorage.com",
			"bucket":   "backups",
		}}).
		AssertDontSee("key-id").
		AssertDontSee("top-secret")
}

func TestStorageKeysAreChecked(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/vault/storage-keys", url.Values{
			"endpoint":          {"javascript://example.com/%0aalert(1)"},
			"secret_access_key": {"top-secret"},
			"notes":             {"Read and write"},
		}).
		AssertInvalid("name", "endpoint", "access_key_id").
		AssertSessionMissingInput("secret_access_key").
		AssertSessionMissingInput("notes")
	client.ActingAs(&user).Post("/vault/storage-keys", url.Values{"name": {"Backups"}, "access_key_id": {"key-id"}}).
		AssertInvalid("secret_access_key")
	client.AssertDatabaseCount("storage_keys", 0)
}

func TestOpeningAStorageKeyNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.Name = "Backups"
		k.Tag = new("Nexudev Staging")
		k.AccessKeyID = crypt.NewEncrypted("key-id")
		k.SecretAccessKey = crypt.NewEncrypted("top-secret")
		k.Notes = new(crypt.NewEncrypted("Read and write"))
	})
	tagged := func(tag string) func(k *models.StorageKey) {
		return func(k *models.StorageKey) { k.Tag = new(tag) }
	}
	client.Create(factories.StorageKey.For(&user, "user"), tagged("Nexudev Staging"))
	client.Create(factories.StorageKey.For(&user, "user"), tagged("Floki"))
	client.Create(factories.StorageKey.For(&user, "user"))
	stranger := client.Create(factories.User)
	client.Create(factories.StorageKey.For(&stranger, "user"), tagged("Someone else's"))
	path := client.Route("storage-keys.show", "key", key.ID)
	browser := client.ActingAs(&user).From(path)

	browser.Get(path).
		AssertInertia("vault/Locked").
		AssertProp("heading", "Backups").
		AssertDontSee("key-id").
		AssertDontSee("top-secret").
		AssertDontSee("Read and write")

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()
	browser.Get(path).
		AssertInertia("vault/StorageKey").
		AssertProp("storageKey.access_key_id", "key-id").
		AssertProp("storageKey.secret_access_key", "top-secret").
		AssertProp("storageKey.notes", "Read and write").
		AssertProp("storageKey.tag", "Nexudev Staging").
		AssertProp("tags", []any{"Floki", "Nexudev Staging"}).
		AssertHeaderContains("Cache-Control", "no-store")

	client.Travel(15 * time.Minute)
	browser.Get(path).AssertInertia("vault/Locked")
}

func TestUsersCanChangeAndDeleteAStorageKey(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.Notes = new(crypt.NewEncrypted("Read and write"))
	})
	path := client.Route("storage-keys.show", "key", key.ID)
	browser := client.ActingAs(&user).From(localPath(path))
	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertRedirectBackWithoutErrors()

	browser.
		Patch(path, url.Values{
			"name":              {"Media"},
			"tag":               {""},
			"endpoint":          {""},
			"bucket":            {""},
			"access_key_id":     {"new-id"},
			"secret_access_key": {"new-secret"},
			"notes":             {""},
		}).
		AssertRedirect(path).
		AssertFlash("toast", "Storage key saved")

	if err := model.Refresh(client.Context(), &key); err != nil {
		t.Fatal(err)
	}
	if key.Name != "Media" || key.Tag != nil || key.Endpoint != nil || key.Bucket != nil || key.AccessKeyID.Value != "new-id" ||
		key.SecretAccessKey.Value != "new-secret" || key.Notes != nil {
		t.Errorf("the storage key wasn't changed: %+v", key)
	}

	browser.Delete(path).AssertRedirect("/vault/storage-keys").AssertFlash("toast", "Storage key deleted")
	client.AssertModelMissing(&key)
}

func TestALockedVaultKeepsItsStorageKeysAsTheyAre(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := client.Create(factories.StorageKey.For(&user, "user"), func(k *models.StorageKey) {
		k.SecretAccessKey = crypt.NewEncrypted("top-secret")
	})
	path := client.Route("storage-keys.show", "key", key.ID)
	browser := client.ActingAs(&user).From(path)

	changed := url.Values{"name": {"Stolen"}, "access_key_id": {"evil"}, "secret_access_key": {"stolen"}}
	browser.Patch(path, changed).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this storage key.")
	browser.Delete(path).
		AssertRedirect(path).
		AssertFlash("toast", "Unlock the vault to change this storage key.")

	if err := model.Refresh(client.Context(), &key); err != nil {
		t.Fatal(err)
	}
	if key.SecretAccessKey.Value != "top-secret" || key.Name == "Stolen" {
		t.Errorf("the storage key changed while the vault was locked: %+v", key)
	}
}

func TestUsersCannotReachTheStorageKeysOfOthers(t *testing.T) {
	client := tests.New(t)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	key := client.Create(factories.StorageKey.For(&owner, "user"))
	path := client.Route("storage-keys.show", "key", key.ID)
	browser := client.ActingAs(&stranger)

	browser.Post("/vault/unlock", url.Values{"password": {"password"}}).AssertValid()
	browser.Get("/vault/storage-keys").AssertProp("storageKeys", []any{})
	browser.Get(path).AssertNotFound()
	browser.Patch(path, url.Values{"name": {"Stolen"}, "access_key_id": {"evil"}, "secret_access_key": {"stolen"}}).
		AssertNotFound()
	browser.Delete(path).AssertNotFound()
	client.AssertModelExists(&key)
}

func TestUsersCanTestTheConnectionOfAStorageKeyBeforeSavingIt(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).
		Respond("account.r2.cloudflarestorage.com/backups?*", httpclienttest.Text(emptyFolder)).
		Respond("account.r2.cloudflarestorage.com/", httpclienttest.Text(bucketList)).
		Respond("refused.example.com/*", httpclienttest.Text(accessDenied).WithStatus(http.StatusForbidden)).
		Respond("down.example.com/*", httpclienttest.FailedConnection()).
		PreventStrayRequests()
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)
	key := func(endpoint, bucket string) map[string]any {
		return map[string]any{
			"endpoint": endpoint, "bucket": bucket, "access_key_id": "key-id", "secret_access_key": "top-secret",
		}
	}

	browser.PostJSON("/vault/storage-keys/connection", key("https://account.r2.cloudflarestorage.com", "backups")).
		AssertOK().
		AssertJSONPath("connected", true).
		AssertJSONPath("message", "Connected. The key opens backups.")
	storage.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, "https://account.r2.cloudflarestorage.com/backups?") && isSigned(req)
	})

	browser.PostJSON("/vault/storage-keys/connection", key("https://account.r2.cloudflarestorage.com", "")).
		AssertJSONPath("connected", true).
		AssertJSONPath("message", "Connected. The key opens 2 buckets.")

	browser.PostJSON("/vault/storage-keys/connection", key("https://refused.example.com", "backups")).
		AssertOK().
		AssertJSONPath("connected", false).
		AssertJSONPath("message", "Access Denied")

	browser.PostJSON("/vault/storage-keys/connection", key("https://down.example.com", "")).
		AssertJSONPath("connected", false).
		AssertJSONPath("message", "The storage can't be reached.")

	client.AssertDatabaseCount("storage_keys", 0)
}

func TestTestingAConnectionNeedsTheKeys(t *testing.T) {
	client := tests.New(t)
	storage := httpclienttest.New(client).PreventStrayRequests()
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PostJSON("/vault/storage-keys/connection", map[string]any{
			"endpoint": "ftp://files.example.com", "bucket": "a/b", "access_key_id": "", "secret_access_key": "",
		}).
		AssertInvalid("endpoint", "bucket", "access_key_id", "secret_access_key")
	storage.AssertNothingSent()
}
