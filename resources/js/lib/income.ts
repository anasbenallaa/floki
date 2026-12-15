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
    /** Only for income in euros, where the amount is in dirhams that the bank credited, and none before. */
    foreign_currency: string | null;
    /** In cents of the foreign currency. */
    foreign_amount: number | null;
    converted_on: string | null;
    /** In euros, and not credited by the bank yet. */
    pending: boolean;
    /** The dirhams for one euro, once the bank credited it. */
    rate: number | null;
    invoice: { id: number; number: string; lines: InvoiceLine[]; issued_on: string; currency: string | null } | null;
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
    country: string;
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
    /** Income in euros that the bank didn't credit yet, of any year. It isn't in the quarters. */
    waiting: Income[];
}

export const incomeCurrency = currencies['self-employed'];

/** Clients in France pay in euros, and all others in dirhams. */
export const currencyOfCountry = (country?: string) => (country === 'FR' ? 'EUR' : incomeCurrency);

/** What an invoice is in: a paid one keeps its currency, while a proforma follows its client. */
export function currencyOfInvoice(invoice?: { proforma: boolean; currency?: string | null }, country?: string) {
    if (invoice && !invoice.proforma) return invoice.currency ?? incomeCurrency;

    return currencyOfCountry(country);
}

/** The rate that the bank gave, like 10.6250. */
export const formatRate = (rate: number) =>
    rate.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 4 });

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
