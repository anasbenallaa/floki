# Vault — SSH Servers & Browser Terminal

Floki's Vault includes a **Servers** section (`/vault/servers`) for storing SSH server credentials (encrypted and write-only) and opening an interactive browser terminal directly inside Floki.

> **Scope:** Web only. SSH servers and terminal sessions are not exposed on the mobile API.

## How it works

1. Open **Vault → Servers** in the sidebar.
2. Click **New server** and enter:
   - **Name** & optional **Tag**
   - **Host / IP** and **Port** (default `22`)
   - **Username** (default `root`)
   - **Authentication**: either **Password** or **SSH private key** (+ optional passphrase)
   - Optional **Notes**
3. Click **Connect** on any server row or server detail page to open a full-page interactive terminal (`xterm.js` + `FitAddon`) connected over WebSocket to Floki's Go backend, which opens a PTY SSH shell using `golang.org/x/crypto/ssh`.

## Security model

- **Encryption at rest:** Passwords, private keys, passphrases, and notes are encrypted at rest with Floki's `APP_KEY` via `go.laravel.com/crypt` (`crypt.Encrypted`), matching the rest of the Vault.
- **Write-only secrets:** Passwords, private keys, and passphrases are **never** returned by any API endpoint, Inertia page prop, or log entry after saving. The edit form shows `••••• saved` and keeps existing secrets when left blank, or replaces them when a new value is submitted.
- **Authentication & ownership:** Every route requires an authenticated, email-verified user and scopes database queries to `models.CurrentUser(r)`.
- **Recent re-authentication:** Opening a terminal or requesting a WebSocket ticket requires unlocking the Vault (password or passkey) within the last **10 minutes** (`vaultunlocks.TerminalUnlockDuration`).
- **Short-lived single-use WebSocket tickets:** Before opening a WebSocket, the browser calls `POST /vault/servers/{server}/terminal/ticket`, which issues a random 32-byte ticket valid for **30 seconds**, bound to the user ID, server ID, and session ID, and stored only as a SHA-256 hash. It is deleted on first use (valid or invalid).
- **Strict Origin verification:** The WebSocket endpoint (`GET /vault/servers/{server}/terminal/ws`) verifies the `Origin` header against `APP_URL` and the request host/scheme before upgrading, rejecting missing, `null`, or cross-origin requests with `403 Forbidden`.
- **Host key pinning (TOFU):**
  - On first connection, Floki records the server's SHA-256 host key fingerprint and algorithm on the `servers` row and displays a confirmation banner.
  - On subsequent connections, if the presented host key does not match the pinned fingerprint, Floki refuses the connection immediately, logs a `host_key_mismatch` audit entry, and displays a warning with expected vs. received fingerprints and a **Reset pinned host key** action (which requires an unlocked vault).
  - Changing a server's `host` or `port` automatically clears the pinned host key.
- **Timeouts & rate limiting:**
  - **Idle timeout:** 15 minutes without user input closes the session cleanly.
  - **Max session duration:** 2 hours.
  - **Rate limiting:** Connect attempts and ticket requests are throttled to 10 requests/minute per user.
- **Audit logging:** Every terminal connection attempt is logged in `server_sessions` (user, server, remote IP, status, start/end timestamps, duration, and safe failure category — never secrets or keystrokes).

## Reverse proxy / Docker / Coolify notes

- Floki's `Dockerfile` needs no extra system packages (SSH is implemented in pure Go via `golang.org/x/crypto/ssh`).
- Behind **Coolify / Traefik** (or Nginx/Caddy), standard WebSocket upgrade headers (`Upgrade: websocket`, `Connection: Upgrade`) work out of the box.
- Make sure `APP_URL` in Coolify matches the exact public origin users visit (e.g., `https://floki.anasbenalla.com`) and that the reverse proxy forwards `X-Forwarded-Proto: https` so the strict `Origin` check matches.
- Floki sends SSH keepalives every 30 seconds to keep active sessions alive through proxies. If your proxy enforces a short idle WebSocket timeout, increase it to at least 15 minutes.
