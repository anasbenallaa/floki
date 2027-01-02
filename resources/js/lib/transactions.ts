import type { ToneType } from '@xco-agency/corex-ui';

import type { Account } from '@/lib/accounts';
import { today } from '@/lib/dates';
import type { IncomeClient } from '@/lib/income';
import { sum } from '@/lib/money';

export type TransactionType = 'in' | 'out' | 'transfer';

export type CategoryKind = 'income' | 'expense' | 'owner' | 'neutral';

export interface Category {
    value: string;
    label: string;
    kind: CategoryKind;
    /** The only way that its money goes, unless it may go either way. */
    type: TransactionType | '';
}

/** Money of the LLC, in cents of its currency, which is the one of its account. */
export interface Transaction {
    id: number;
    type: TransactionType;
    date: string;
    /** Nothing for an expense that the owner paid personally. */
    account_id: number | null;
    to_account_id: number | null;
    amount: number;
    currency: string;
    /** What the account was charged as well, or what was kept of money that came in. */
    fee: number;
    /** What reached the other account of a transfer, in its currency. */
    to_amount: number | null;
    usd_rate: number;
    mad_rate: number;
    category: string | null;
    client_id: number | null;
    counterparty: string | null;
    description: string | null;
    note: string | null;
    /** Details are still missing, so it's in the balances but not yet in the numbers. */
    is_draft: boolean;
    /** Who paid or got paid. */
    name: string;
    amount_usd: number;
}

/** What a month came to, in cents of a dollar. */
export interface Totals {
    revenue: number;
    expenses: number;
    profit: number;
    /** What the owner took out of the company. */
    withdrawals: number;
}

export interface Line {
    category: string;
    label: string;
    amount: number;
}

export interface Filing {
    deadline: string;
    label: string;
    year: number;
    due_on: string;
    extended_to: string | null;
    /** The filing of the year before, if there's one. */
    last: { year: number; filed_on: string } | null;
}

export interface Ledger {
    /** The number of the one that's shown. */
    quarter: number;
    entries: Transaction[];
    months: Totals[];
    /** The last year to compare this one with, if it had any transactions. */
    before: { months: Totals[]; soFar: Totals } | null;
    /** The profit in cents of a dirham, at the rate of each transaction's day. */
    profitMAD: number;
    profitAndLoss: { revenue: Line[]; expenses: Line[] };
    /** What went between the company and its owner, which Form 5472 reports. */
    owner: Line[];
    /** January is 1. */
    lockedMonths: number[];
    accounts: Account[];
    categories: Category[];
    currencies: string[];
    clients: IncomeClient[];
    filings: Filing[];
    formedOn: string | null;
    /** Of the latest transactions, to start new ones with. */
    lastRates: { mad: number | null; usd: Record<string, number> };
    /** Null unless an account of the company is with Wise. */
    wise: WiseStatus | null;
    /** Null unless an account of the company is with Stripe. */
    stripe: StripeStatus | null;
}

interface SyncEntry<Report> {
    id: number;
    createdAt: string;
    eventId?: string;
    report: Report;
}

export interface WiseStatus {
    /** Whether the server has an API token. */
    connected: boolean;
    syncedAt: string | null;
    report: {
        added: number;
        drafts: number;
        skipped: string[];
        /** In cents. */
        balances: { account: string; currency: string; wise: number; floki: number }[];
        error?: string;
    } | null;
    history?: SyncEntry<NonNullable<WiseStatus['report']>>[];
}

export interface StripeStatus {
    /** Whether STRIPE_WEBHOOK_SECRET is configured on the server. */
    connected: boolean;
    /** Whether STRIPE_API_KEY is configured to fetch Stripe fees and customer details. */
    hasApiKey: boolean;
    lastEventAt: string | null;
    openDrafts: number;
    report: {
        eventType: string;
        added: number;
        drafts: number;
        skipped: string[];
        error?: string;
    } | null;
    history?: SyncEntry<NonNullable<StripeStatus['report']>>[];
}

export const ledgerCurrency = 'USD';

/** January is 0. */
export const monthOf = ({ date }: { date: string }) => Number(date.slice(5, 7)) - 1;

export const monthsOfQuarter = (quarter: number) => [3, 2, 1].map((fromEnd) => quarter * 3 - fromEnd);

export function quarterTotals({ months }: Ledger, quarter: number) {
    const totals = monthsOfQuarter(quarter).map((month) => months[month]);

    return {
        revenue: sum(totals.map(({ revenue }) => revenue)),
        profit: sum(totals.map(({ profit }) => profit)),
    };
}

export const isLocked = ({ lockedMonths }: Ledger, month: number) => lockedMonths.includes(month + 1);

interface Status {
    label: string;
    tone: ToneType;
}

/** Whether a quarter has drafts to finish, and whether its months are done. */
export function quarterStatus(ledger: Ledger, quarter: number, year: number): Status {
    const months = monthsOfQuarter(quarter);
    const drafts = ledger.entries.filter((entry) => entry.is_draft && months.includes(monthOf(entry))).length;
    const now = today();
    const started = months.filter((month) => firstDayOf(year, month) <= now);

    if (drafts > 0) return { label: drafts === 1 ? '1 draft' : `${drafts} drafts`, tone: 'warning' };
    if (started.length === 0) return { label: 'Upcoming', tone: 'neutral' };
    if (started.length === 3 && months.every((month) => isLocked(ledger, month))) {
        return { label: 'Locked', tone: 'success' };
    }
    if (firstDayOf(year, months[2] + 1) > now) return { label: 'Current', tone: 'info' };

    return { label: 'Open', tone: 'neutral' };
}

/** January is 0, and December + 1 is the next January. */
export function firstDayOf(year: number, month: number) {
    const day = new Date(Date.UTC(year, month, 1));

    return day.toISOString().slice(0, 10);
}

export function lastDayOf(year: number, month: number) {
    return new Date(Date.UTC(year, month + 1, 0)).toISOString().slice(0, 10);
}

/** How soon a deadline is, until it's filed. */
export function filingStatus({ due_on }: Filing): Status {
    const now = today();

    if (now > due_on) return { label: 'Overdue', tone: 'critical' };

    const days = (Date.parse(due_on) - Date.parse(now)) / (24 * 60 * 60 * 1000);

    if (days > 30) return { label: 'Upcoming', tone: 'neutral' };

    return { label: days === 0 ? 'Due today' : days === 1 ? 'Due tomorrow' : `Due in ${days} days`, tone: 'warning' };
}

export const incomeUrl = (year: number, quarter: number) => `/income/llc/${year}?quarter=${quarter}`;
