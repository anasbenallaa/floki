import { router } from '@inertiajs/react';
import type { IconType } from '@xco-agency/corex-ui';

import { type Line, totals } from '@/lib/expenses';
import { sum } from '@/lib/money';
import type { Uptime } from '@/lib/uptime';

export type CardID =
    | 'overview'
    | 'income'
    | 'uptime'
    | 'cashflow'
    | 'expenses'
    | 'clients'
    | 'llc'
    | 'spending'
    | 'vault';

/** The share of a wide dashboard's row that a card takes. Narrower screens give cards more of it. */
export type CardSize = 'small' | 'medium' | 'large' | 'full';

/** The cards are in the order they're shown. */
export interface DashboardCard {
    id: CardID;
    size: CardSize;
    hidden: boolean;
}

export const cardNames: Record<CardID, { label: string; icon: IconType }> = {
    overview: { label: 'This year', icon: 'chart-vertical' },
    income: { label: 'Revenue', icon: 'incoming' },
    uptime: { label: 'Uptime', icon: 'status-active' },
    cashflow: { label: 'Revenue and expenses', icon: 'chart-histogram-growth' },
    expenses: { label: 'Expenses', icon: 'wallet' },
    clients: { label: 'Top clients', icon: 'person' },
    llc: { label: 'LLC', icon: 'business-entity' },
    spending: { label: 'Biggest expenses', icon: 'chart-horizontal' },
    vault: { label: 'Vault', icon: 'key' },
};

export const cardSizes: { size: CardSize; label: string }[] = [
    { size: 'small', label: 'Small' },
    { size: 'medium', label: 'Medium' },
    { size: 'large', label: 'Large' },
    { size: 'full', label: 'Full width' },
];

/** On a grid of 12 columns, which is one column on phones and two on tablets. */
export const cardSpans: Record<CardSize, string> = {
    small: '@3xl:col-span-6 @6xl:col-span-4',
    medium: '@3xl:col-span-6',
    large: '@6xl:col-span-8',
    full: '',
};

/** In cents for every month of a year, from January. */
export type Months = number[];

/** The last year, to compare this one with. */
export interface YearBefore {
    months: Months;
    /** What it had come to on the same day as today. */
    soFar: number;
}

/** The self-employed revenue of this year, in cents of a dirham. */
export interface Income {
    months: Months;
    before: YearBefore | null;
    /** Starts with the client that paid the most. */
    clients: { name: string; amount: number }[];
}

/** The self-employed expenses of this year, in cents of a dirham. */
export interface Expenses {
    lines: Line[];
    /** What lending and borrowing add to every month. */
    loans: Months;
    before: YearBefore | null;
}

/** The LLC's year, in cents of a dollar, except for the profit in dirhams. */
export interface Ledger {
    revenue: Months;
    expenses: Months;
    profitMAD: Months;
    before: YearBefore | null;
    beforeMAD: YearBefore | null;
}

/** A login without its secrets. */
export interface Shortcut {
    id: number;
    websites: string[];
    username: string | null;
}

/** What the cards show. Hidden cards leave out what only they need. */
export interface DashboardData {
    income?: Income;
    expenses?: Expenses;
    ledger?: Ledger;
    uptime?: Uptime;
    logins?: Shortcut[];
}

const dataProps: (keyof DashboardData)[] = ['income', 'expenses', 'ledger', 'uptime', 'logins'];

/** What the expenses come to in every month, with the loans. */
export function expenseTotals({ lines, loans }: Expenses) {
    return totals([...lines, { amounts: loans }]);
}

/** The months that have started, which are all of them in the past. */
export function startedMonths(amounts: Months, today: Date) {
    return amounts.slice(0, today.getMonth() + 1);
}

/** Sorts the parts of a whole from the largest, and puts the smallest together when there are too many. */
export function largestFirst(parts: { name: string; amount: number }[], shown: number) {
    const sorted = parts.filter(({ amount }) => amount > 0).sort((a, b) => b.amount - a.amount);
    if (sorted.length <= shown) return sorted;

    const rest = sorted.slice(shown - 1);

    return [
        ...sorted.slice(0, shown - 1),
        { name: `${rest.length} others`, amount: sum(rest.map(({ amount }) => amount)), isRest: true },
    ];
}

/**
 * Saves the cards, and loads what a card that's shown again needs. The page keeps its own cards meanwhile, so another
 * change can follow right away.
 */
export function saveCards(cards: DashboardCard[], data: DashboardData) {
    router.put(
        '/dashboard/cards',
        { cards: cards.map(({ id, size, hidden }) => ({ id, size, hidden })) },
        {
            only: ['cards', ...dataProps.filter((name) => data[name] === undefined)],
            preserveScroll: true,
            preserveState: true,
            showProgress: false,
        },
    );
}

export function resetCards(onReset: (cards: DashboardCard[]) => void) {
    router.delete('/dashboard/cards', {
        only: ['cards', ...dataProps],
        preserveScroll: true,
        preserveState: true,
        onSuccess: ({ props }) => onReset(props.cards as DashboardCard[]),
    });
}
