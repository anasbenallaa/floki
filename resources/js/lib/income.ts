import type { ToneType } from '@xco-agency/corex-ui';

import { today } from '@/lib/dates';
import { currencies } from '@/lib/invoices/invoice';
import type { InvoiceLine } from '@/lib/invoices/lines';
import { sum } from '@/lib/money';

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
    /** What its invoice is for. */
    note: string | null;
    invoice: { id: number; number: string; lines: InvoiceLine[] } | null;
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
    declaration: Declaration | null;
}

interface Declaration {
    revenue: number;
    declared_on: string;
    proof_path: string | null;
    payment_notice_path: string | null;
}

/** The files from the website of the state that can be kept with a declaration. */
export const papers = [
    { field: 'proof', column: 'proof_path', label: 'Declaration', slug: 'proof' },
    { field: 'payment_notice', column: 'payment_notice_path', label: 'Payment notice', slug: 'payment-notice' },
] as const;

export type Paper = (typeof papers)[number];

export const paperUrl = (year: number, quarter: number, { slug }: Paper) =>
    `/income/declarations/${year}/${quarter}/${slug}`;

export interface IncomeClient {
    id: number;
    name: string;
}

interface YearBefore {
    /** With the revenue, in cents. */
    months: number[];
    quarters: Quarter[];
    /** The quarters without what came in later than on the same day as today. */
    soFar: Quarter[];
}

export interface Books {
    /** The number of the one that's shown. */
    quarter: number;
    quarters: Quarter[];
    entries: Income[];
    /** The last year to compare this one with, if it had any income. */
    before: YearBefore | null;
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

export function monthOf({ received_on }: Income) {
    return Number(received_on.slice(5, 7)) - 1;
}

/** What came in during each month of a quarter that has started. */
export function monthlyRevenue(quarter: Quarter, entries: Income[]) {
    const now = today();

    return monthsOf(quarter)
        .filter((month) => `${quarter.starts_on.slice(0, 4)}-${String(month + 1).padStart(2, '0')}-01` <= now)
        .map((month) => sum(entries.filter((income) => monthOf(income) === month).map(({ amount }) => amount)));
}

export const quarterOf = (day: string) => Math.ceil(Number(day.slice(5, 7)) / 3);

/** The page with the quarter that a day is in. */
export const incomeUrl = (day: string) => `/income/self-employed/${day.slice(0, 4)}?quarter=${quarterOf(day)}`;

/** The day to start with for new income: today, or the first day of a time that's over. */
export function newDayIn(first: string, last: string) {
    const now = today();

    return now > last ? first : now;
}

interface Status {
    label: string;
    tone: ToneType;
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
