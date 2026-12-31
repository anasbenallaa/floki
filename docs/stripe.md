# Stripe webhook sync

Floki can automatically record Stripe payments, processing fees, payouts to Wise, and refunds in the LLC ledger as they happen via Stripe webhooks.

## Setup

1. In LLC settings, make sure your Stripe account is active, has **Stripe** as its provider, and matches your Stripe settlement currency (e.g. `USD`).
2. In the Stripe Dashboard, open **Developers > API keys > Create restricted key** (read-only):
   - **Balance transaction sources**: Read
   - **Charges**: Read
   - **Customers**: Read
   - All write permissions: None (Floki only ever makes `GET` requests to Stripe).
3. In the Stripe Dashboard, open **Developers > Webhooks > Add endpoint**:
   - **Endpoint URL**: `https://floki.anasbenalla.com/webhooks/stripe`
   - **Events to listen to**:
     - `charge.succeeded`
     - `payout.paid`
     - `refund.created`
4. Copy the webhook **Signing secret** (`whsec_...`) and the restricted API key (`rk_live_...`).
5. Set these environment variables in Coolify and redeploy (never commit them):

| Variable | Purpose |
| --- | --- |
| `STRIPE_WEBHOOK_SECRET` | Webhook signing secret (`whsec_...`). Required to accept and verify `Stripe-Signature` headers. Without it, the webhook endpoint rejects all requests with `503`. |
| `STRIPE_API_KEY` | Read-only restricted API key (`rk_live_...`). Used only for `GET` requests to fetch balance transactions (for exact settlement amounts and processing fees) and customer names when omitted from the charge. |

## Security

- Every request to `POST /webhooks/stripe` must carry a valid `Stripe-Signature` header verified with HMAC-SHA256, constant-time comparison, and a 5-minute timestamp tolerance.
- Unsigned, invalid, expired, or unconfigured requests are rejected immediately (`400` or `503`).
- Floki never logs or exposes `STRIPE_API_KEY` or `STRIPE_WEBHOOK_SECRET`.

## What each event records

- **`charge.succeeded`**:
  - Records a **Money in** row on the Stripe account for the gross settlement amount.
  - If the customer matches a saved Floki client (by email or name), it links the client and categorizes it as **Client revenue**.
  - Otherwise, it checks past transactions with the same name (same rules as Wise sync); if unknown, it is added as a **draft** to categorize.
  - When a processing fee is present on the balance transaction, a separate **Money out** row is added under **Bank and payment fees** so the Floki Stripe balance matches Stripe.
- **`payout.paid`**:
  - Records a **Transfer** from the Stripe account to the active LLC bank account in the same currency (preferring Wise).
  - If the payout carries an instant-payout fee, a separate **Bank and payment fees** row is added on the Stripe account.
  - **Wise deduplication**: When Wise sync runs, incoming `STRIPE` credits that match an existing Stripe-to-Wise transfer of the same amount within 7 days are automatically recognized and recorded in `wise_imports` without creating a duplicate row or altering the transfer.
- **`refund.created`**:
  - Records a **Money out** draft row on the Stripe account for the refunded amount so the Stripe balance stays accurate while you confirm its category.

## Idempotency & locked months

- Every imported Stripe ID (`txn_...`, `ch_...`, `po_...`, `re_...`) is stored in `stripe_imports`. Re-delivered webhooks are ignored so transactions are never added twice, even if edited or deleted later.
- Existing transactions whose note already contains the Stripe ID are also recognized without creating duplicates.
- If an event's month is **locked**, Floki skips adding the transaction and notes it on the **Stripe sync** card.
