# Exporting the self-employed invoices as one PDF

On the self-employed income page, **Export invoices (PDF)** puts the PDF of the year, or of one quarter, in a queue.
The dialog closes right away. A notification in the bell tells when the PDF is ready, and clicking it downloads it.

## How it works

1. The request stores a row in `invoice_exports` (`pending`). A second request for the same organization and period
   while one is waiting or being made doesn't add another row.
2. The `invoice-exports` tick runs every 5 seconds in the web server process (no separate worker is needed). It takes
   one export at a time. An export that was being made when the app stopped goes back to the queue.
3. It computes a fingerprint of the organization, its logo, signature and stamp, the invoice designs, and each invoice
   and its client (ids and `updated_at`). If `invoice-exports/{organization}/{fingerprint}.pdf` already exists, the
   export is ready right away and nothing is drawn again. Changing an invoice, a client, the design or the stamp
   changes the fingerprint, so the PDF is made again.
4. Otherwise a headless Chromium on the server opens `/internal/invoice-exports/{id}?token=...`. The token is random,
   only its hash is stored, and it only works while that export is being made. The page draws each invoice with the
   same React paper as the single-invoice download, makes one PDF with each invoice on its own page, and sends it back
   to the app, which stores it.
5. The user gets a notification "Invoices PDF ready — 2026 (Q4)". Its link goes to `/income/invoice-exports/{id}`,
   which needs a signed-in user of that self-employed organization and streams the file. The bucket is never public.
   After two failed tries the user gets "Invoices PDF failed — …".

Proformas aren't included. Invoices are ordered by date, then number.

## Coolify

- Nothing to start: the queue runs inside the app. Chromium is installed in the Docker image.
- Storage uses the app's existing `s3` disk, with the same credentials and Cloudflare R2 bucket as the rest of the app.
  Invoice exports use this disk whenever `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_BUCKET` are set,
  even if `FILESYSTEM_DISK` is `local`. No new environment variables are needed if these are already set in Coolify:
  - `AWS_ACCESS_KEY_ID`
  - `AWS_SECRET_ACCESS_KEY`
  - `AWS_BUCKET`
  - `AWS_ENDPOINT`: the S3 endpoint of the R2 account, `https://<account-id>.r2.cloudflarestorage.com`
  - `AWS_DEFAULT_REGION`: `auto` for R2
  - `AWS_USE_PATH_STYLE_ENDPOINT` (optional): `true` to put the bucket name in the URL path
  - `AWS_SESSION_TOKEN` (optional): only for temporary credentials
- If the credentials and bucket aren't set, the PDFs are kept on the local disk `storage/app/private/invoice-exports`,
  which is lost on redeploy unless that folder is a persistent volume.
- `CHROME_PATH` is only needed outside Docker, when Chromium isn't on the `PATH`.
- Keep the bucket private. Downloads always go through Floki.
