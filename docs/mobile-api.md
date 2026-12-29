# Mobile API

JSON API under `/api/v1` for the Floki iOS app (`anasbenallaa/floki-mobile`). Amounts are integer cents.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | /login | Password step, returns a challenge and approval code (202) |
| POST | /login/verify | 202 while pending, 201 with the token once approved |
| POST | /logout | Revoke this device |
| GET | /me | User and device |
| GET | /home | Year-to-date revenue, expenses, profit per organization |
| GET | /income/{llc\|self-employed}/{year}?month= | Ledger, months with lock status, quarters, accounts |
| GET | /invoices, /invoices/{id} | Invoices and proformas |
| GET | /expenses/{org}/{year} | Expense sheet |
| POST | /expenses/{org}/{year} | Add one expense line |
| GET, POST | /clients | List (with identifier rules), create |
| GET, PUT | /clients/{id} | Read, replace |
| GET | /alerts?unread=1 | Latest 100 alerts |
| PATCH | /alerts/{id} | Mark read |
| POST | /alerts/read | Mark all read |
| GET | /search?q= | Search clients, income, transactions, invoices, expenses |

## Security model

**Sign-in.** `POST /api/v1/login` checks email and password but never returns a token. Every new device, with or without passkeys, must be approved from a signed-in web session: the phone shows a 6-digit code and the owner types it in **Settings → Mobile devices**. The phone then exchanges its secret challenge (once) at `POST /api/v1/login/verify`. Requests expire after 10 minutes, only one waits per user, and 5 wrong codes cancel it. Native passkey sign-in comes later (it needs Associated Domains on the server).

**Tokens.** 256-bit random bearer tokens, shown once and stored only as SHA-256 hashes. A token expires after 30 idle days (sliding) and after 90 days at most. Logout, **Revoke** in Settings → Mobile devices, or a password change ends it. MCP and WhatsApp keys and web sessions are not accepted.

**Rate limits.** Login: 5 failures per email or 10 per IP lock sign-in for 15 minutes, then 1 hour, then 24 hours, on top of per-email and per-IP request limits. Verification: 30/min per IP and 20/min per challenge; approval codes 6/min. Each token: 120/min and 3,000/hour. 30 bad tokens from one IP in 10 minutes are blocked. Unknown email, wrong password and unverified account give the same error.

**Transport.** Outside local and testing, plain HTTP is refused (403) and HSTS is sent. No CORS on `/api/v1`, cookies are ignored and never set, responses are `no-store`, and JSON bodies are capped at 64 KB (512 KB for invoice designs). Upload routes accept multipart bodies with their own caps: 100 MB for bucket files, and the web limits elsewhere.

**Authorization.** Every query is scoped to the token's user or their organizations; another user's record is a 404. Responses contain no password hashes or stored keys. Vault and Buckets need elevation (below) and stay out of search.

**Writes.** Clients use the web form's validation. Adding an expense appends one line under a row lock and is refused for a locked LLC month or a declared self-employed quarter.

**Audit.** Failed logins, requests, approvals, denials, wrong codes, new devices, logouts and revocations are recorded in `mobile_audits` and shown on the settings page. A sign-in request and a new device also raise a Security alert.

## Notes

- HTTPS detection relies on the reverse proxy sending `X-Forwarded-Proto: https` from a trusted private network, as Coolify does.
- The migrations only create `mobile_devices`, `mobile_logins` and `mobile_audits`, and add the nullable column `mobile_devices.elevated_until`.
- `GET /assistant`, `POST /assistant/messages` and the proposal routes return the web assistant's JSON unchanged. Writes still need an explicit confirmation.
- `PUT`/`DELETE /expenses/{org}/{year}/lines/{line}` edit or remove one line, return the sheet, and refuse changes to locked months.

## Pages

These routes run the same handlers, actions and validation as the web app, with the same input fields. Each request gets a throwaway in-memory session that is never stored.

- A read returns `{"page": "loans/Index", "data": {...}}`, where `data` holds the props of the web page, deferred props included. Cursor lists add `"next": {"param": "after", "value": "..."}`.
- A write returns `{"ok": true, "message": "...", "location": "/loans/3"}`. Validation errors are 422 with `errors`. Some web handlers report a failure from an outside service (storage, WhatsApp, Wise) in `message`.
- Previews, connection tests and invoice images return `{"ok": true, "data": {...}}`.
- File routes return the bytes. Multipart PUT and PATCH are sent as POST with `_method`.

| Method | Path |
| --- | --- |
| GET, POST, DELETE | /elevation |
| DELETE | /clients/{client} |
| PATCH | /clients/statuses |
| GET | /income/{organization}/{year}/details |
| POST | /income |
| PATCH, DELETE | /income/{income} |
| PUT | /income/{income}/receipt |
| PUT, DELETE | /income/declarations/{year}/{quarter} |
| GET | /income/declarations/{year}/{quarter}/{paper} |
| POST | /income/llc/transactions |
| PATCH, DELETE | /income/llc/transactions/{transaction} |
| POST | /income/llc/wise-sync |
| PUT, DELETE | /income/llc/locked-months/{year}/{month} |
| PUT, DELETE | /income/llc/filings/{deadline}/{year} |
| GET | /invoice-form |
| POST | /invoices |
| GET | /invoices/{invoice}/details |
| PATCH, DELETE | /invoices/{invoice} |
| POST | /invoices/{invoice}/confirmation |
| PUT, DELETE | /expenses/{organization}/{year}/lines/{line} |
| GET, POST | /loans |
| GET, PATCH, DELETE | /loans/{loan} |
| POST | /loans/{loan}/payments |
| DELETE | /loans/{loan}/payments/{payment} |
| GET, POST | /electricity |
| GET | /electricity/create |
| POST | /electricity/preview |
| GET, PATCH, DELETE | /electricity/{statement} |
| POST, DELETE | /electricity/{statement}/confirmation |
| PUT, DELETE | /electricity/{statement}/payment |
| GET | /uptime/{type?} |
| GET | /uptime/{type}/{monitor} |
| GET, POST | /whatsapp/clients |
| PATCH, DELETE | /whatsapp/clients/{client} |
| POST | /whatsapp/clients/{client}/numbers |
| GET, PATCH, DELETE | /whatsapp/numbers/{number} |
| POST, DELETE | /whatsapp/numbers/{number}/pairing |
| GET | /whatsapp/diagnostics |
| GET, POST | /whatsapp/send |
| GET | /whatsapp/api-keys |
| DELETE | /whatsapp/api-keys/{key} |
| GET, PATCH | /settings/profile |
| GET, POST, DELETE | /settings/avatar |
| PUT | /settings/password |
| GET | /settings/passkeys |
| DELETE | /settings/passkeys/{passkey} |
| GET | /settings/devices |
| DELETE | /settings/devices/{device} |
| DELETE | /settings/devices/requests/{login} |
| GET | /settings/mcp |
| DELETE | /settings/mcp/{key} |
| GET, PATCH | /settings/self-employed |
| GET, PATCH | /settings/llc |
| POST | /settings/{organization}/documents |
| GET, DELETE | /settings/{organization}/documents/{document} |
| POST | /settings/llc/accounts |
| PATCH, DELETE | /settings/llc/accounts/{account} |
| GET, PATCH | /settings/electricity |
| GET, POST | /settings/invoices |
| GET, PATCH, DELETE | /settings/invoices/{design} |
| POST | /settings/invoices/{design}/default |
| POST | /settings/invoices/{design}/images |
| GET | /organizations/{organization}/{file} |
| GET | /organizations/{organization}/invoices/{image} |
| GET | /assistant |
| POST | /assistant/messages |
| POST | /assistant/proposals/{proposal}/confirmation |
| DELETE | /assistant/proposals/{proposal} |

### Behind elevation

| Method | Path |
| --- | --- |
| POST | /whatsapp/api-keys |
| POST | /settings/mcp |
| GET | /buckets |
| GET | /buckets/{storage}/{bucket} |
| GET | /buckets/{storage}/{bucket}/metrics |
| GET, POST, DELETE | /buckets/{storage}/{bucket}/files |
| POST, DELETE | /buckets/{storage}/{bucket}/folders |
| GET, POST | /vault/logins |
| GET, PATCH, DELETE | /vault/logins/{login} |
| POST | /vault/logins/{login}/reveal |
| GET, POST | /vault/storage-keys |
| GET, PATCH, DELETE | /vault/storage-keys/{key} |
| POST | /vault/storage-keys/{key}/reveal |
| POST | /vault/storage-keys/connection |
| GET, POST | /vault/email-accounts |
| GET, PATCH, DELETE | /vault/email-accounts/{account} |
| POST | /vault/email-accounts/{account}/reveal |
| POST | /vault/email-accounts/connection |
| GET, POST | /vault/cloudflare-tokens |
| GET, PATCH, DELETE | /vault/cloudflare-tokens/{token} |
| POST | /vault/cloudflare-tokens/{token}/reveal |
| POST | /vault/cloudflare-tokens/connection |

## Elevation

`POST /elevation` with `{"password": "..."}` opens the vault, the buckets and key creation to **that device only** for 15 minutes. Use doesn't extend it, and `DELETE /elevation` ends it early. Without it those routes answer 423 with `"code": "elevation_required"`. Five wrong passwords per user lock elevation for 15 minutes, then 1 hour, then 24 hours. The password, profile and passkey forms share that lockout.

- Vault lists and details hold metadata only. A detail lists the names of stored secrets in `secrets`.
- `POST /vault/{kind}/{id}/reveal` with an optional `field` returns `data.secrets` and `hide_after` seconds. Every reveal is audited with the record's kind and id, never its value.
- On `PATCH`, a secret sent as `null` keeps its stored value.
- New MCP and WhatsApp keys are returned once in `secret`.
- Bucket files are streamed through the API; presigned links aren't handed out.

## Left on the web

- Approving a new device stays in a web session, so a stolen phone token can't enroll another device. The app can list, deny and revoke.
- Adding a passkey needs Associated Domains. The app lists and removes passkeys.
- Changing the password or the email signs the device out.
