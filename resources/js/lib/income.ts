import type { Badge } from '@xco-agency/corex-ui';
import type { ComponentProps } from 'react';

import { today } from '@/lib/dates';
import { months } from '@/lib/expenses';
import { currencies } from '@/lib/invoices/invoice';

/** Money that a client paid. */
export interface Income {
    id: number;
    /** Nothing for someone who isn't saved as a client. */
    client_id: number | null;
    name: string;
    /** In cents, as the tax. */
    amount: number;
    tax: number;
    received_on: string;
    note: string | null;
}

/** What three months bring in and cost, in cents. */
export interface Quarter {
    number: number;
    revenue: number;
    tax: number;
    cnss: number;
    fee: number;
    /** The tax, the CNSS and the fee together. */
    due: number;
    profit: number;
    starts_on: string;
    ends_on: string;
    /** The last day to declare and pay. */
    due_on: string;
    /** With the revenue that was declared, as the income may have changed since. */
    declaration: { revenue: number; declared_on: string } | null;
}

export interface IncomeClient {
    id: number;
    name: string;
}

export interface Books {
    /** The number of the one that's shown. */
    quarter: number;
    quarters: Quarter[];
    entries: Income[];
    clients: IncomeClient[];
    revenueLimit: number;
    clientLimit: number;
    clientsAboveLimit: string[];
}

export const incomeCurrency = currencies['self-employed'];

/** The months of a quarter, where January is 0. */
export function monthsOf({ number }: Quarter) {
    return [3, 2, 1].map((fromEnd) => number * 3 - fromEnd);
}

/** Writes the months of a quarter like Jan – Mar. */
export function formatMonths(quarter: Quarter) {
    const [first, , last] = monthsOf(quarter).map((month) => months[month].slice(0, 3));

    return `${first} – ${last}`;
}

export function monthOf({ received_on }: Income) {
    return Number(received_on.slice(5, 7)) - 1;
}

/** The day to start with for new income: today, or the first day of a time that's over. */
export function newDayIn(first: string, last: string) {
    const now = today();

    return now > last ? first : now;
}

interface Status {
    label: string;
    tone: ComponentProps<typeof Badge>['tone'];
}

export function statusOf({ declaration, starts_on, ends_on, due_on }: Quarter): Status {
    const now = today();

    if (declaration) return { label: 'Declared', tone: 'success' };
    if (now < starts_on) return { label: 'Upcoming', tone: 'neutral' };
    if (now <= ends_on) return { label: 'Current', tone: 'info' };
    if (now > due_on) return { label: 'Not declared', tone: 'critical' };

    const days = (Date.parse(due_on) - Date.parse(now)) / (24 * 60 * 60 * 1000);

    return { label: days === 0 ? 'Due today' : days === 1 ? 'Due tomorrow' : `Due in ${days} days`, tone: 'warning' };
}
