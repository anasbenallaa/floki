import { sum } from '@/lib/money';

import payoneer from '../../images/providers/payoneer.webp';
import paypal from '../../images/providers/paypal.webp';
import stripe from '../../images/providers/stripe.webp';
import wise from '../../images/providers/wise.webp';

export type AccountType = 'bank' | 'processor';

export const providers = {
    wise: { name: 'Wise', logo: wise },
    payoneer: { name: 'Payoneer', logo: payoneer },
    paypal: { name: 'PayPal', logo: paypal },
    stripe: { name: 'Stripe', logo: stripe },
};

export type Provider = keyof typeof providers;

/** The same ones as on the server. */
export const currencies = ['USD', 'EUR', 'GBP', 'CAD', 'AUD', 'CHF'];

export interface Account {
    id: number;
    name: string;
    type: AccountType;
    provider: Provider | null;
    currency: string;
    opening_balance: number;
    opened_on: string | null;
    statement_balance: number | null;
    statement_on: string | null;
    is_active: boolean;
    /** What the transactions left in it, from its opening balance. */
    balance: number;
    /** What the last statement says more than the books did on its day. */
    statement_difference: number | null;
    /** Which keep it from being deleted. */
    has_transactions: boolean;
}

/** What one unit of every currency is worth in dollars. */
export type Rates = Record<string, number>;

/** Returns undefined while the rate is missing. */
export function balanceInDollars({ currency, balance }: Account, rates: Rates = {}) {
    const rate = currency === 'USD' ? 1 : rates[currency];

    return rate && Math.round(balance * rate);
}

export function totalInDollars(accounts: Account[], rates?: Rates) {
    const balances = accounts.map((account) => balanceInDollars(account, rates));

    return balances.every((balance) => balance !== undefined) ? sum(balances) : undefined;
}

/** Has the accounts of a provider together, and the ones without a provider on their own. */
export function groupAccounts(accounts: Account[]) {
    return [...Map.groupBy(accounts, ({ id, provider }) => provider ?? id).values()];
}
