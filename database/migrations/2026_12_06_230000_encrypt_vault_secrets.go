package migrations

import (
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// vaultSecrets are the columns of the vault that hold an encrypted value, which the models read and write through
// crypt.Encrypted.
var vaultSecrets = []struct{ table, column string }{
	{"logins", "password"},
	{"logins", "notes"},
	{"storage_keys", "access_key_id"},
	{"storage_keys", "secret_access_key"},
	{"storage_keys", "notes"},
}

// encryptVaultSecrets makes room for the encrypted access key IDs, which the models now keep encrypted like the
// rest of the secrets, and encrypts the ones that were saved as they were entered.
func encryptVaultSecrets(ctx context.Context) error {
	err := schema.Alter(ctx, "storage_keys", func(table *schema.Blueprint) {
		table.Text("access_key_id").Change()
	})
	if err != nil {
		return err
	}

	return EncryptVaultSecrets(ctx)
}

// EncryptVaultSecrets encrypts every secret of the vault that still holds plain text, with the key of the
// application (the connection binds a crypt.Encrypted as its ciphertext, and fails if APP_KEY isn't set), and leaves the ones that are encrypted. It can run again without changing anything.
func EncryptVaultSecrets(ctx context.Context) error {
	type row struct {
		ID    int64
		Value string
	}

	for _, secret := range vaultSecrets {
		rows, err := db.Select[row](ctx, fmt.Sprintf(
			`select id, %[1]s as value from %[2]s where %[1]s is not null order by id`, secret.column, secret.table))
		if err != nil {
			return err
		}

		for _, row := range rows {
			if isEncrypted(row.Value) {
				continue
			}

			_, err := db.Exec(ctx, fmt.Sprintf(`update %s set %s = $1 where id = $2`, secret.table, secret.column),
				crypt.NewEncrypted(row.Value), row.ID)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// isEncrypted tells a payload of the encrypter from text, by its shape, so that one that another key encrypted isn't
// encrypted again.
func isEncrypted(value string) bool {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil {
		return false
	}

	var payload struct {
		IV    string `json:"iv"`
		Value string `json:"value"`
		MAC   string `json:"mac"`
		Tag   string `json:"tag"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}

	return payload.IV != "" && payload.Value != "" && (payload.MAC != "" || payload.Tag != "")
}
