# WhatsApp through Wasla

Floki is the front of [Wasla](https://github.com/nexudev/wasla), the headless WhatsApp connector. Wasla only keeps the
WhatsApp sessions (QR or pairing-code linking, reconnecting, status, logout) and a paced send queue. Everything people
see lives in Floki: clients, their numbers, API keys, the QR screen and the diagnostics. WhatsApp opens on
**Numbers** (`/whatsapp/clients`); there is no Chats page anymore, and old `/whatsapp/chats…` links redirect to Numbers.

```
other systems ──(API key)──▶ Floki ──(signed HTTP, /api/v1)──▶ Wasla ──▶ WhatsApp
                             ▲                                   │
                             └──────(signed webhooks)────────────┘
```

**The contract is Wasla's [`docs/API.md`](https://github.com/nexudev/wasla/blob/feat/headless-connector/docs/API.md)**
(branch `feat/headless-connector`, [nexudev/wasla#6](https://github.com/nexudev/wasla/pull/6)), plus its media
extension ([nexudev/wasla#7](https://github.com/nexudev/wasla/pull/7), branch `feat/media`: files, mark read, media
download). Floki works with both: a Wasla without #7 still sends and receives text, and refuses the rest with clear
errors (see [Files](#files)). Floki follows the contract; this
page only says how. All of Floki's knowledge of Wasla is in the `wasla/` package (signing, client, event types), and
`actions/whatsapp.go` applies the events. When API.md changes, those are the places to follow it.

## Setup

| Where | Variable | Value |
| --- | --- | --- |
| Floki | `WASLA_URL` | Wasla's address on the private Docker network. Default `http://wasla:8000` (no `/api/v1`, Floki adds it). Never a public domain. |
| Floki | `WASLA_SECRET` | The shared secret: `openssl rand -hex 32`. Without it Floki doesn't call Wasla and refuses webhooks (`503`). |
| Wasla | `FLOKI_WEBHOOK_URL` | `http://<floki-container>:8000/webhooks/wasla`, e.g. `http://floki:8000/webhooks/wasla`. |
| Wasla | `WASLA_SECRET` | The same value as Floki's. |
| Both (optional) | `WASLA_MAX_IMAGE_BYTES`, `WASLA_MAX_VIDEO_BYTES`, `WASLA_MAX_AUDIO_BYTES`, `WASLA_MAX_DOCUMENT_BYTES`, `WASLA_MAX_STICKER_BYTES` | The largest file per type (defaults 16 MB, 64 MB, 16 MB, 100 MB, 500 KB). Floki checks them before it sends a file, so set the same values in Floki if you changed them in Wasla. Floki's API route accepts a body of the largest, base64 encoded. |
| Wasla (optional) | `WASLA_MEDIA_URL_ALLOWLIST` | Hosts that `media.url` may name, if you want Wasla to fetch files. Empty disables `url`. |

Both apps need to share a Docker network in Coolify ("Connect To Predefined Network"), and their clocks in sync (NTP),
as signatures are only good for 5 minutes.

## Signing (both ways)

Per API.md: `X-Wasla-Timestamp`, `X-Wasla-Nonce` (32 random hex characters, new for each request) and
`X-Wasla-Signature: sha256=<hex HMAC-SHA256(WASLA_SECRET, "<ts>\n<nonce>\n<METHOD>\n<path with query>\n<raw body>")>`.
`wasla/signature_test.go` checks API.md's test vector.

- **Requests to Wasla** sign the exact path on the request line, `/api/v1/...` (under any path that `WASLA_URL` has).
- **Webhooks** (`POST /webhooks/wasla`, no session, no CSRF, signature only) are verified against `POST` and the
  request's own path and query. Floki refuses (`401`, `{"message": "Invalid signature.", "reason": "..."}`) a wrong
  signature, a timestamp more than 5 minutes away, a malformed nonce, and a nonce it has seen in the last 11 minutes
  (`wasla_webhook_nonces`).

## Floki → Wasla

| Call | When Floki makes it |
| --- | --- |
| `POST /api/v1/sessions` `{"id"}` | Before pairing a number, with the number's session ID (`floki-<24 hex>`). Idempotent (201/200). |
| `POST /api/v1/sessions/{id}/pairing` `{}` or `{"phone"}` | "Show the QR code" / "New QR code", or "Get a pairing code" for a phone number. |
| `GET /api/v1/sessions/{id}/pairing` | Every 3 s while a number's page waits for the scan (the QR rotates). A `404` marks the number logged out. |
| `DELETE /api/v1/sessions/{id}/pairing` | "Unlink from WhatsApp": the chats stay, and the number can pair again. |
| `DELETE /api/v1/sessions/{id}` | Deleting a number (a `404` counts as done). |
| `POST /api/v1/sessions/{id}/messages` `{to, text \| media, reference, reply_to?}` | Each message sent through `POST /api/whatsapp/messages`. `reference` is Floki's `flk-…` ID of the pending message; Wasla's `id` is kept too. A refusal keeps the message as failed. A file (`media`) can take up to 5 minutes, as Wasla uploads it to WhatsApp before answering, so that call alone waits 5½ minutes (the rest wait 20 s). |
| `POST /api/v1/sessions/{id}/chats/{jid}/read` `{message_ids, sender?}` | `POST /api/whatsapp/chats/{jid}/read`: up to 100 messages per call, one sender per call in a group. `204`. |
| `GET /api/v1/sessions/{id}/messages/{message}/media` | `GET /api/whatsapp/messages/{id}/media`: signed with an empty body, streamed through to the caller. |

The client also has `GET /sessions/{id}`, `PATCH /sessions/{id}` (`min_interval_seconds`) and
`GET /sessions/{id}/messages/{message}`, which the UI doesn't use yet.

## Wasla → Floki

Each event is `{id, type, session, occurred_at, data}`. Floki:

- **Dedupes on `(session, id)`** (`wasla_webhook_events`, kept 3 days, longer than Wasla's ~1 day of retries) and applies
  the event in the same transaction as that record, so a retry after a lost answer changes nothing (`200`,
  `"duplicate": true`). Messages are also unique per `(number, WhatsApp message id)`.
- Finds the number by `session` only; every write is scoped to that number. Events for a session that no number has
  are acknowledged and ignored.

| `type` | What Floki does |
| --- | --- |
| `session.status` | Status, phone, JID, WhatsApp name, QR code / pairing code, reason. **Latest wins by `occurred_at`**: an older status delivered late is ignored (`status_changed_at`). `qr` shows as "Waiting for scan". |
| `message` | Keeps the message once (person chats get the sender's push name). A live incoming message adds to the chat's unread count; one the owner sent from the phone (`from_me`) resets it. `reaction` / `edit` / `revoke` change the message named by `target_id` (reactions by sender, "Edited", "This message was deleted"). Media is kept as its description (kind, mimetype, size, length, file name, `sha256`, `ptt`) with `downloadable` and `download_path` when Wasla says it can stream the file (see [Files](#files)); a later delivery of the same message (a `history.sync`) makes a message that Floki already has downloadable. If the message they change hasn't arrived yet, they wait in `whatsapp_pending_changes` (one row per kind, and per sender for reactions, keeping the latest) and are applied when it arrives, live, in `history.sync`, or once a message Floki sent gets its WhatsApp ID. Changes apply in `occurred_at` order: a later edit wins over an earlier one, a deleted message stays deleted, and each sender's reaction only moves forward in time. Pending changes older than 7 days are ignored and cleaned up. |
| `history.sync` | Creates the conversations (name, unread count) and keeps their messages, oldest first, without counting them as unread. Safe to receive twice and alongside live messages. |
| `receipt` | `delivered` / `read` / `played` move outgoing messages forward only; `read_self` clears the chat's unread count. |
| `message.sent` / `message.failed` | Found by `reference` (or Wasla's `id`): sets WhatsApp's message ID and `sent`, or `failed` with the error and Wasla's `reason` (`failure_reason`: `session_logged_out`, `invalid_recipient`, `session_not_found`, `send_failed`). For a file it also completes what the message keeps about it (size, `sha256`, mimetype). |

**History only arrives at pairing.** WhatsApp sends past chats once, right after a number is linked. Numbers that were
linked before (in the old Wasla dashboard) have to scan the QR code again in Floki to bring their chats.

## Floki's own API for other systems

Each client gets API keys (`flk_…`, shown once; only a SHA-256 hash is kept). A key only reaches its client's numbers.
Send it as `Authorization: Bearer flk_…` or `X-Api-Key: flk_…`. `number` (the number's session ID or phone) may be left
out when the client has one number. All three endpoints share a limit of 120 requests per minute per key.

### `POST /api/whatsapp/messages`: text

```sh
curl -X POST https://<floki-domain>/api/whatsapp/messages \
  -H "Authorization: Bearer flk_…" -H "Content-Type: application/json" \
  -d '{"number": "floki-…", "to": "+212 600 000000", "text": "Your order shipped", "reply_to": "3EB0…"}'
```

`reply_to` is the WhatsApp ID of a message in the same chat. Answers: `202` queued, `401` bad key, `404` not one of the
client's numbers, `409` the number isn't linked, `422` invalid input, `502` Wasla refused it (the message is kept as
`failed`). The answer is `{"data": {id, number, to, type: "text", text, media: null, status, error, reason, message_id, reply_to, created_at}}`.

### Files

Same endpoint, with a file instead of `text` (the text of a file is its `caption`: sending both is a `422`).

**Multipart** (`file` plus fields; the type, mimetype and name come from the file when you leave them out):

```sh
curl -X POST https://<floki-domain>/api/whatsapp/messages \
  -H "Authorization: Bearer flk_…" \
  -F to="+212 600 000000" -F caption="Your invoice" -F file=@invoice.pdf

# a voice note, which has to be Ogg/Opus
curl -X POST https://<floki-domain>/api/whatsapp/messages -H "Authorization: Bearer flk_…" \
  -F to=212600000000 -F type=audio -F ptt=true -F file=@note.ogg
```

Fields: `to`, `number`, `reply_to`, `caption`, `type` (`image`, `video`, `audio`, `document` or `sticker`; inferred from the
mimetype: JPEG/PNG are images, MP4/3GPP videos, Ogg/MP3/M4A/AAC/AMR audio, WebP a sticker, anything else a document),
`mimetype` (by default what the file's bytes say, or its name when the bytes only say text or zip), `file_name`
(by default the upload's name; required for a document), `ptt`, `sha256` (checked, and sent on to Wasla).

**JSON**, with the file as base64 (standard or URL-safe, a `data:…;base64,` prefix is fine) or as a URL:

```sh
curl -X POST https://<floki-domain>/api/whatsapp/messages \
  -H "Authorization: Bearer flk_…" -H "Content-Type: application/json" \
  -d '{"to": "+212 600 000000", "media": {"type": "document", "mimetype": "application/pdf", "file_name": "invoice.pdf",
       "caption": "Your invoice", "data": "JVBERi0xLjQK…"}}'
```

`media` is `{data | url, mimetype, type?, file_name?, caption?, ptt?, sha256?}`. With `url`, **Wasla** fetches the file
(Floki doesn't), only from the hosts in its `WASLA_MEDIA_URL_ALLOWLIST` and signing the request with `WASLA_SECRET`, so
Floki can't check its size: Wasla does.

| Type | Content types | Limit |
| --- | --- | --- |
| `image` | `image/jpeg`, `image/png` | 16 MB |
| `video` | `video/mp4`, `video/3gpp` (sent without a preview) | 64 MB |
| `audio` | `audio/ogg`, `audio/mpeg`, `audio/mp4`, `audio/aac`, `audio/amr`; `ptt` needs Ogg/Opus | 16 MB |
| `document` | any, with `file_name` | 100 MB |
| `sticker` | `image/webp` | 500 KB |

Floki checks the type, content type, size, caption (4096 characters, images, videos and documents only), `ptt` and
`sha256` itself, with the same rules as Wasla and before sending anything to it, and answers like Wasla does. **Errors**
are `{"message", "error": "<code>", "errors"?: {"<field>": ["…"]}}`:

| Status | `error` | When |
| --- | --- | --- |
| `413` | `media_too_large` | Over the limit of its type. |
| `415` | `unsupported_mimetype` | Content type not accepted for the type, or a voice note that isn't Ogg. |
| `422` | `invalid_media` | Bad `type`, no or two of file/`data`/`url`, no `mimetype`, a document without `file_name`, caption on audio or a sticker, `ptt` on anything but audio, bad base64 or `url`, `sha256` that doesn't match, or `text` together with a file. |
| `409` | `not_linked` / `not_connected` | The number isn't linked, or is linked but offline (Wasla uploads the file before it answers, so the number has to be online). Retry once it's connected. |
| `502` | `upload_failed` | WhatsApp refused the upload. |
| `503` | `gateway_unavailable` | Wasla's gateway process isn't up. |
| `502` | `wasla_unreachable`, `wasla_unauthorized`, `wasla_not_found` | Wasla doesn't answer; refuses Floki's signature (`WASLA_SECRET`, clocks); or doesn't know the number or the call, as a Wasla without media does. |

The refused-by-Wasla cases keep the message as `failed` (`reason` has the code) and answer with it in `data`. `202` is
`{"data": {id, number, to, type, caption, text: null, media: {mimetype, size, file_name, sha256, ptt}, status: "queued", …}}`.

**Where the file goes, and why Floki keeps no copy.** The file is read in memory, checked, base64 encoded and sent to
Wasla in the same request, and Wasla answers only after it uploaded it to WhatsApp (and queues just the upload's result).
So a failure comes back to the caller, who still has the file and retries, and Floki never needs the file again: there are
no retries on Floki's side to keep it for, and nothing in the database or a bucket. The message row keeps only the type
(`kind`), the caption (`body`) and `media` (mimetype, size, name, `sha256`, `ptt`). The cost is memory: a request holds
the file about three times (upload, base64, JSON), so a 100 MB document takes about 350 MB while it's sent. Size the
container for that, or lower `WASLA_MAX_DOCUMENT_BYTES` in Floki and Wasla.

### `POST /api/whatsapp/chats/{jid}/read`: mark read

```sh
# some messages, by their WhatsApp IDs
curl -X POST "https://<floki-domain>/api/whatsapp/chats/212600000000@s.whatsapp.net/read" \
  -H "Authorization: Bearer flk_…" -H "Content-Type: application/json" -d '{"message_ids": ["3EB0…", "3EB1…"]}'

# everything that came in and wasn't marked yet (the phone number works as the chat too)
curl -X POST https://<floki-domain>/api/whatsapp/chats/212600000000/read -H "Authorization: Bearer flk_…"
```

Floki tells WhatsApp (blue ticks) about messages that **came in** to the chat, marks them (`read_at`) and lowers the chat's
unread count, as Wasla sends no receipt for what it marks itself. In a group it makes one call to Wasla per sender, and
100 messages per call. Answers `200 {"data": {number, chat, marked, message_ids}}` (`marked: 0` when nothing was left, with
no call to Wasla), `404` no such number or chat, `422` an ID that isn't a message that came into the chat, `409`
`not_linked` / `not_connected`, `502` `read_failed`. If Wasla refuses part way, the answer says how many it marked.

### `GET /api/whatsapp/messages/{id}/media`: download a file that came in

```sh
curl -OJ https://<floki-domain>/api/whatsapp/messages/3EB0D0C5A1F2D3E4B5A6/media -H "Authorization: Bearer flk_…"
```

`{id}` is the message's WhatsApp ID (the `message_id` of a message), or Floki's own numeric `id`. Floki asks Wasla (signed
`GET`, empty body) and streams the file through with Wasla's `Content-Type`, `Content-Length` and file name (`Content-Disposition:
attachment`), plus `X-Content-Type-Options: nosniff`. Add `?number=` when two numbers of the client have the same message.
Errors are `{"message", "error"}`:

| Status | `error` | When |
| --- | --- | --- |
| `404` | `message_not_found` | Not a message of this client's numbers. |
| `404` | `media_not_found` | The message has no file, Floki sent it (Wasla keeps only what a number **receives**), or it came before Wasla could keep it (`downloadable` is false: only files received after Wasla #7 is deployed, and for 90 days). |
| `409` | `ambiguous_message` / `not_connected` | Two numbers have it (add `?number=`) / the number is offline. |
| `410` | `media_expired` | WhatsApp's servers no longer have the file. |
| `502` / `503` | `download_failed`, `wasla_*`, `gateway_unavailable` | As above. |

Floki can't list messages through the API yet, so a system that wants the files of incoming messages needs their IDs
from somewhere else.

## When nothing arrives or nothing sends

Open **Numbers → run the diagnostics** (`/whatsapp/diagnostics`). It checks, in order: Floki's settings, that Wasla answers
`GET /up`, that Wasla accepts a signed call, the clocks, that every number has a session in Wasla, that Wasla's webhooks
arrive (and why Floki refused the last one), and messages stuck as queued or failed. The first check that fails is the cause.

Why it can break, and what each side logs (grep these):

| Symptom | Cause | Log line |
| --- | --- | --- |
| QR code shows, but the number never turns *Connected* by itself, no chats, sent messages stay *queued* | Wasla's webhooks don't get in. Floki refuses a `Host` that isn't `APP_URL`'s, and Wasla posts to `http://floki:8000/…` (fixed: `/webhooks/wasla` skips the host check; the signature is its authentication). Or `FLOKI_WEBHOOK_URL` is wrong, or empty. | Wasla: `floki webhook answered 400 to …`; Floki: `wasla webhook refused` or `wasla webhook taken` |
| `401` / "Invalid signature" in Floki | `WASLA_SECRET` differs (stray quote or space), or the clocks are more than 5 minutes apart | Floki: `wasla: request refused … status=401 hint=…`; Wasla: `rejected an unsigned or badly signed API request … reason=…` |
| "Wasla isn't answering at …" | Not on the same Docker network, wrong `WASLA_URL`, Wasla down | Floki: `wasla: request failed` |
| `404` from Wasla | `WASLA_URL` points at a Wasla without `/api/v1` (its `main` branch is only a scaffold: deploy `staging`) | Floki: `wasla: request refused … status=404` |
| Files, mark read or downloads answer `wasla_not_found` (404) or text works but files fail | Wasla is a version without media ([nexudev/wasla#7](https://github.com/nexudev/wasla/pull/7) not deployed) | Floki: `wasla: request refused … status=404` |
| A file is refused with `media.url` … not allowed | `url` is off unless the host is in Wasla's `WASLA_MEDIA_URL_ALLOWLIST`; send `data` instead | Wasla: `422 invalid_media` |
| Number "unknown to Wasla" | Wasla's database/volume was replaced | Floki: `wasla event for a session that no number has: ignored` |

Chats come only from webhooks: WhatsApp sends the past chats once, right after a number is linked (`history.sync`), and
Wasla has no call to list chats later. A number that was linked before has to be linked again to bring them.
