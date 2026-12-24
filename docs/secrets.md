# Secrets and APP_KEY

The vault keeps what it must show again, so it **encrypts** its secrets instead of hashing them. A hash can't be
turned back into the password, and the vault has to reveal and copy it.

## What is encrypted

Everything goes through the framework's own encrypter (`go.laravel.com/crypt`, the `crypt.Encrypted[T]` model type),
with `APP_KEY` and the cipher of `APP_CIPHER`, which defaults to AES-256-CBC with an HMAC-SHA256 over the payload. A
value that someone changed in the database fails to decrypt, and every value has a random IV of its own.

| Table          | Column              | Notes                              |
| -------------- | ------------------- | ---------------------------------- |
| `logins`       | `password`          |                                    |
| `logins`       | `notes`             |                                    |
| `storage_keys` | `access_key_id`     | Encrypted since the vault submenu. |
| `storage_keys` | `secret_access_key` |                                    |
| `storage_keys` | `notes`             |                                    |
| `passkeys`     | `credential`        |                                    |

Left in plain text on purpose, as the vault lists and searches them while it's locked: `logins.websites`,
`logins.username`, `storage_keys.name`, `endpoint` and `bucket`. User passwords are bcrypt hashes. The Uptime Kuma API
key (`UPTIME_KUMA_API_KEY`) lives in the environment, not in the database. So does the Wise API token (`WISE_API_TOKEN`).

A secret leaves the server only on the page of one login or storage key, after the vault is unlocked with the password
or a passkey, and with `Cache-Control: no-store`. The lists carry none of them, `crypt.Encrypted` refuses to encode as
JSON and prints as `Encrypted([redacted])` in logs, and the fields are kept out of the flashed input of a failed form
(`Errors.DontFlash` in `bootstrap/app.go`).

`database/migrations/2026_12_06_230000_encrypt_vault_secrets.go` encrypts rows that still hold plain text. It skips
values that already are a payload of the encrypter, so it can run again.

## APP_KEY

- It must be set in the environment of the app **and** the queue container. `.env.example` has it empty; create one
  with `./app key:generate` (or `go run . key:generate`).
- If `APP_KEY` changes or is lost, the encrypted columns above become unreadable, and so does every session cookie.
  Keep a copy of the key somewhere other than the server, next to the backups of the database.
- To rotate it, move the old key into `APP_PREVIOUS_KEYS` (comma separated, with the `base64:` prefix), then run
  `./app key:generate --force`. Values are read with either, and written with the new one when they are saved again.
- Don't change `APP_CIPHER` once data is encrypted, as the old values would no longer be readable, even with the old
  key in `APP_PREVIOUS_KEYS`.
- Restoring a backup of the database onto a server with another `APP_KEY` gives unreadable secrets. Restore the key
  with it.
