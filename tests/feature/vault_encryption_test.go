package feature_test

import (
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

type vaultSecret struct{ table, column string }

var storedSecrets = []vaultSecret{
	{"logins", "password"},
	{"logins", "notes"},
	{"storage_keys", "access_key_id"},
	{"storage_keys", "secret_access_key"},
	{"storage_keys", "notes"},
}

func rawSecret(t *testing.T, client *laraveltest.Client, secret vaultSecret) string {
	t.Helper()

	rows, err := db.Select[struct{ Value string }](client.Context(),
		"select "+secret.column+" as value from "+secret.table+" order by id limit 1")
	if err != nil || len(rows) != 1 {
		t.Fatalf("couldn't read %s.%s: %v", secret.table, secret.column, err)
	}

	return rows[0].Value
}

func TestTheSecretsOfTheVaultAreEncryptedInTheDatabase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Login.For("user", &user), func(l *models.Login) {
		l.Password = crypt.NewEncrypted("hunter2")
		l.Notes = new(crypt.NewEncrypted("Ask Sara for access"))
	})
	client.Create(factories.StorageKey.For("user", &user), func(k *models.StorageKey) {
		k.AccessKeyID = crypt.NewEncrypted("AKIA-key-id")
		k.SecretAccessKey = crypt.NewEncrypted("top-secret")
		k.Notes = new(crypt.NewEncrypted("Read and write"))
	})

	want := map[vaultSecret]string{
		storedSecrets[0]: "hunter2",
		storedSecrets[1]: "Ask Sara for access",
		storedSecrets[2]: "AKIA-key-id",
		storedSecrets[3]: "top-secret",
		storedSecrets[4]: "Read and write",
	}
	for secret, plain := range want {
		stored := rawSecret(t, client, secret)
		if stored == plain {
			t.Errorf("%s.%s is stored as it was entered", secret.table, secret.column)
		}

		got, err := crypt.DecryptString(client.Context(), stored)
		if err != nil || got != plain {
			t.Errorf("%s.%s doesn't decrypt to what was saved: %q, %v", secret.table, secret.column, got, err)
		}
	}

	// A nonce of its own for each value, so that two equal secrets don't look alike...
	first, _ := crypt.EncryptString(client.Context(), "same")
	second, _ := crypt.EncryptString(client.Context(), "same")
	if first == second {
		t.Error("two encryptions of a value are the same")
	}
}

func TestASecretThatWasChangedInTheDatabaseDoesntDecrypt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	key := client.Create(factories.StorageKey.For("user", &user), func(k *models.StorageKey) {
		k.AccessKeyID = crypt.NewEncrypted("AKIA-key-id")
		k.SecretAccessKey = crypt.NewEncrypted("top-secret")
	})

	stored := rawSecret(t, client, storedSecrets[3])
	raw, _ := base64.StdEncoding.DecodeString(stored)
	var payload map[string]string
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	// Changes one byte of the ciphertext, which the MAC of the payload covers...
	value, _ := base64.StdEncoding.DecodeString(payload["value"])
	value[0] ^= 1
	payload["value"] = base64.StdEncoding.EncodeToString(value)
	changed, _ := json.Marshal(payload)

	_, err := db.Exec(client.Context(), `update storage_keys set secret_access_key = $1 where id = $2`,
		base64.StdEncoding.EncodeToString(changed), key.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = model.Query[models.StorageKey]().Find(client.Context(), key.ID)
	if !errors.Is(err, crypt.ErrInvalidMAC) {
		t.Errorf("a secret that was changed was read anyway: %v", err)
	}
}

func TestTheMigrationEncryptsTheSecretsThatAreStillPlainText(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()

	already, _ := crypt.EncryptString(ctx, "already-encrypted")
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, append([]any{user.ID}, args...)...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`insert into logins (user_id, websites, password, notes, created_at, updated_at)
		values ($1, '["a.example.com"]', 'plain-password', 'plain notes', now(), now())`)
	exec(`insert into storage_keys (user_id, name, access_key_id, secret_access_key, notes, created_at, updated_at)
		values ($1, 'Plain', 'plain-key-id', 'plain-secret', null, now(), now())`)
	exec(`insert into storage_keys (user_id, name, access_key_id, secret_access_key, created_at, updated_at)
		values ($1, 'Done', $2, $2, now(), now())`, already)

	if err := migrations.EncryptVaultSecrets(ctx); err != nil {
		t.Fatal(err)
	}

	for _, plain := range []string{"plain-password", "plain notes", "plain-key-id", "plain-secret"} {
		client.AssertDatabaseMissing("logins", db.Values{"password": plain})
		client.AssertDatabaseMissing("logins", db.Values{"notes": plain})
		client.AssertDatabaseMissing("storage_keys", db.Values{"access_key_id": plain})
		client.AssertDatabaseMissing("storage_keys", db.Values{"secret_access_key": plain})
	}

	login, err := model.Query[models.Login]().First(ctx)
	if err != nil || login.Password.Value != "plain-password" || login.Notes.Value != "plain notes" {
		t.Errorf("the login doesn't read as it was: %+v, %v", login, err)
	}
	keys, err := model.Query[models.StorageKey]().OrderBy("id").Get(ctx)
	if err != nil || len(keys) != 2 {
		t.Fatalf("the storage keys can't be read: %v", err)
	}
	if keys[0].AccessKeyID.Value != "plain-key-id" || keys[0].SecretAccessKey.Value != "plain-secret" || keys[0].Notes != nil {
		t.Errorf("the storage key doesn't read as it was: %+v", keys[0])
	}

	// Running it again leaves the secrets as they are, instead of encrypting the encrypted ones...
	before := rawSecret(t, client, storedSecrets[3])
	if err := migrations.EncryptVaultSecrets(ctx); err != nil {
		t.Fatal(err)
	}
	if rawSecret(t, client, storedSecrets[3]) != before {
		t.Error("a secret that was encrypted was encrypted again")
	}
	done, err := model.Query[models.StorageKey]().Where("name", "=", "Done").First(ctx)
	if err != nil || done.AccessKeyID.Value != "already-encrypted" || done.SecretAccessKey.Value != "already-encrypted" {
		t.Errorf("a secret that was encrypted changed: %+v, %v", done, err)
	}
}
