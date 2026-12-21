# Embedded WhatsApp Engine

Floki runs WhatsApp directly inside the Go application process using [whatsmeow](https://go.mau.fi/whatsmeow) (pure Go, `CGO_ENABLED=0`, no external Wasla service, no Chrome or Node sidecar).

## Architecture

- **Device & Signal keys**: Stored in Floki's existing Postgres database via `whatsmeow/store/sqlstore` (auto-migrated `whatsmeow_*` tables). No local volume or SQLite file is required.
- **Session mapping**: `whatsapp_numbers.session_id` maps to `whatsapp_numbers.jid`.
- **Startup & Reconnect**: On server startup, Floki initializes the `sqlstore` container (retrying briefly if Postgres is still starting) and reconnects every linked number automatically. `whatsmeow` handles WebSocket auto-reconnects.
- **Graceful Shutdown**: On `SIGTERM`, Floki cancels active QR pairing goroutines, disconnects every active session cleanly (without logging out), and drains pending events.
- **Paced Outbound Queue**: Outbound messages are queued in `whatsapp_messages` with a per-number `scheduled_at` slot spaced by `WA_MIN_INTERVAL_SECONDS` (default `15` seconds) plus small jitter so bursts never hammer WhatsApp.
- **Media**:
  - Outbound media is validated and uploaded to WhatsApp *before* queueing; raw file bytes are never stored in Postgres.
  - Inbound media download keys are stored in `whatsapp_inbound_media` (pruned automatically after 90 days) and decrypted/streamed on demand via `GET /api/whatsapp/messages/{message}/media`.

## Deployment Requirements (Coolify / Docker)

- **Single replica only**: Run **1** Floki container per Postgres database. WhatsApp allows only one active companion connection per device; running two replicas will cause `StreamReplaced` disconnects.
- **Migrating from Wasla**: Existing `whatsapp_clients`, `whatsapp_numbers`, `whatsapp_api_keys`, and `whatsapp_messages` stay intact. Numbers previously linked in Wasla will not have `whatsmeow_*` device keys in Floki's database yet—open each number in Floki and scan its QR code (or use a phone pairing code) once to link it directly.
- **Removed environment variables**: `WASLA_URL` and `WASLA_SECRET` are no longer used and can be removed from Coolify.

## Optional Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `WA_MIN_INTERVAL_SECONDS` | `15` | Minimum seconds between outbound messages per WhatsApp number |
| `WA_LOG_LEVEL` | `WARN` | whatsmeow log level (`ERROR`, `WARN`, `INFO`, `DEBUG`) |
| `WA_PROXY_URL` | *(empty)* | Optional HTTP/SOCKS5 proxy URL for WhatsApp connections |
| `WA_MAX_IMAGE_BYTES` | `16777216` (16 MB) | Max image upload size (JPEG/PNG) |
| `WA_MAX_VIDEO_BYTES` | `67108864` (64 MB) | Max video upload size (MP4/3GPP) |
| `WA_MAX_AUDIO_BYTES` | `16777216` (16 MB) | Max audio/voice-note upload size |
| `WA_MAX_DOCUMENT_BYTES` | `104857600` (100 MB) | Max document upload size |
| `WA_MAX_STICKER_BYTES` | `512000` (500 KB) | Max WebP sticker upload size |
