import type { Rates } from '@/lib/accounts';
import { named, nameIn } from '@/lib/income-form';
import { parseAmount } from '@/lib/money';
import type { Category, Ledger, Transaction, TransactionType } from '@/lib/transactions';

/** Takes the place of an account for an expense that the owner paid personally. */
export const paidByOwner = 'owner';

export interface TransactionData {
    type: TransactionType;
    date: string;
    /** The ID of an account, or paidByOwner. */
    account: string;
    /** Only for what the owner paid, as an account has a currency of its own. */
    currency: string;
    amount: string;
    fee: string;
    to_account: string;
    to_amount: string;
    usd_rate: string;
    mad_rate: string;
    category: string;
    /** The ID of a client, or the name of someone who isn't saved as one. */
    client: string;
    description: string;
    note: string;
    is_draft: boolean;
}

const amountText = (cents: number | null) => (cents ? (cents / 100).toFixed(2) : '');

/** Writes a rate without the digits that floats add. */
const rateText = (rate: number | null | undefined) => (rate ? String(Number(rate.toPrecision(10))) : '');

export function newTransactionData(
    ledger: Ledger,
    date: string,
    type: TransactionType,
    rates?: Rates,
): TransactionData {
    const account = ledger.accounts.find(({ is_active }) => is_active);

    return {
        type,
        date,
        account: account ? String(account.id) : type === 'out' ? paidByOwner : '',
        currency: 'USD',
        amount: '',
        fee: '',
        to_account: '',
        to_amount: '',
        usd_rate: account ? rateOf(account.currency, ledger, rates) : '',
        mad_rate: rateText(ledger.lastRates.mad),
        category: '',
        client: '',
        description: '',
        note: '',
        is_draft: false,
    };
}

export function transactionData(transaction: Transaction): TransactionData {
    const { type, date, account_id, to_account_id, client_id, counterparty } = transaction;

    return {
        type,
        date,
        account: account_id ? String(account_id) : paidByOwner,
        currency: transaction.currency,
        amount: amountText(transaction.amount),
        fee: amountText(transaction.fee),
        to_account: to_account_id ? String(to_account_id) : '',
        to_amount: amountText(transaction.to_amount),
        usd_rate: ['USD', 'MAD'].includes(transaction.currency) ? '' : rateText(transaction.usd_rate),
        mad_rate: rateText(transaction.mad_rate),
        category: transaction.category ?? '',
        client: client_id ? String(client_id) : counterparty ? named(counterparty) : '',
        description: transaction.description ?? '',
        note: transaction.note ?? '',
        is_draft: transaction.is_draft,
    };
}

/** What one unit of a currency was worth in dollars the last time, or today without one. */
export function rateOf(currency: string, { lastRates }: Ledger, rates?: Rates) {
    if (currency === 'USD' || currency === 'MAD') return '';

    return rateText(lastRates.usd[currency] ?? rates?.[currency]);
}

/** The categories that fit the way that the money goes, and what the owner paid personally. */
export function categoriesFor(categories: Category[], { type, account }: TransactionData) {
    return categories.filter(
        (category) =>
            (category.type === '' || category.type === type) &&
            (account !== paidByOwner || category.kind === 'expense'),
    );
}

/** What the server gets instead. The server tells about text that's no amount or rate. */
export function transactionInput(data: TransactionData) {
    const isTransfer = data.type === 'transfer';
    const isOwner = data.account === paidByOwner;
    const name = nameIn(data.client);

    return {
        type: data.type,
        date: data.date,
        account_id: isOwner || !data.account ? null : Number(data.account),
        currency: isOwner ? data.currency : null,
        amount: cents(data.amount),
        fee: data.fee.trim() ? cents(data.fee) : 0,
        to_account_id: isTransfer && data.to_account ? Number(data.to_account) : null,
        to_amount: isTransfer && data.to_amount.trim() ? cents(data.to_amount) : null,
        usd_rate: rate(data.usd_rate),
        mad_rate: rate(data.mad_rate),
        category: isTransfer ? null : data.category || null,
        client_id: isTransfer || name !== undefined || !data.client ? null : Number(data.client),
        counterparty: isTransfer ? null : (name ?? null),
        description: data.description,
        note: data.note,
        is_draft: data.is_draft,
    };
}

const cents = (text: string) => parseAmount(text) ?? 'invalid';

/** Takes a comma for the decimals too. */
function rate(text: string) {
    if (!text.trim()) return null;

    const value = Number(text.trim().replace(',', '.'));

    return Number.isFinite(value) ? value : 'invalid';
}
