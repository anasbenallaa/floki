# Wise sync

Floki can add what's new in the Wise account to the LLC ledger: every 3 days, and with **Force sync** on the income page.

## Setup

1. In Wise, open the business account, then **Settings > API tokens**, and create a token. A read-only token is enough.
2. Set `WISE_API_TOKEN` in the environment of the app (in Coolify), and redeploy. Never commit it.
3. In LLC settings, the Wise account must have **Wise** as its provider, and the currency of the balance.

| Variable | |
| --- | --- |
| `WISE_API_TOKEN` | Personal API token. Without it, nothing is synced. |
| `WISE_PROFILE_ID` | Only needed when the token has more than one business profile. |
| `WISE_SYNC_FROM` | Optional first day that a sync may add, like `2026-12-01`. |

Wise gives balance statements to personal tokens for accounts registered in the US, Canada, Australia, New Zealand,
Singapore and Malaysia.

## What a sync does

It reads the statement of each Wise balance for the last 30 days (or back to a week before the last sync that worked)
and only ever **adds** transactions. It never changes or deletes one.

A movement isn't added when:

- a transaction's note has its Wise ID (`TRANSFER-…`, `CARD_TRANSACTION-…`);
- a sync took it before, even if its transaction was edited or deleted since;
- a transaction of the same amount is within 2 days of it (it's listed under **Not added**);
- its month is locked.

New rows follow the books: a top-up is an owner contribution of what was paid plus a fee row, and a transfer is what
reached the other side plus a fee row. The category and the client come from the last transaction with the same name.
A name that the books don't know is added as a **draft** to categorize. Drafts count in the balances, not in the profit.
