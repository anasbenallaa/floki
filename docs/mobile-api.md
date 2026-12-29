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

**Transport.** Outside local and testing, plain HTTP is refused (403) and HSTS is sent. No CORS on `/api/v1`, cookies are ignored and never set, responses are `no-store`, and bodies are capped at 64 KB.

**Authorization.** Every query is scoped to the token's user or their organizations; another user's record is a 404. Responses use explicit fields and contain no passwords, hashes, keys or vault data. Vault and Buckets are not exposed and are left out of search.

**Writes.** Clients use the web form's validation. Adding an expense appends one line under a row lock and is refused for a locked LLC month or a declared self-employed quarter.

**Audit.** Failed logins, requests, approvals, denials, wrong codes, new devices, logouts and revocations are recorded in `mobile_audits` and shown on the settings page. A sign-in request and a new device also raise a Security alert.

## Notes

- HTTPS detection relies on the reverse proxy sending `X-Forwarded-Proto: https` from a trusted private network, as Coolify does.
- The migration only creates `mobile_devices`, `mobile_logins` and `mobile_audits`.
- Assistant endpoints (`/api/v1/assistant/...`) follow after PR #41 is merged, reusing its streaming and confirmation flow.
