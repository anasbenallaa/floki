import { formatDate } from '@/lib/dates';
import { quarterOf } from '@/lib/income';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import { type Comparisons, type ListColumn, type ListView, passes } from '@/lib/lists';
import { hasWords } from '@/lib/search';

export type QuarterTab = 'all' | '1' | '2' | '3' | '4';

/** Which invoices the list shows. */
export type InvoiceView = ListView<QuarterTab, 'year' | 'client'>;

export type InvoiceColumn = 'number' | 'client' | 'date' | 'quarter' | 'description' | 'amount';

/** The columns share the room, as amounts don't reach the right side of a last one that takes the rest. */
const sharing = (minWidth: number) => ({ minWidth, width: `minmax(${minWidth}px, ${minWidth}fr)` });

export const invoiceColumns: ListColumn<InvoiceColumn>[] = [
    {
        key: 'number',
        label: 'Invoice',
        visible: true,
        minWidth: 110,
        hideable: false,
        reorderable: false,
        sort: 'descending',
    },
    { key: 'client', label: 'Client', visible: true, ...sharing(200), sort: 'ascending' },
    { key: 'date', label: 'Date', visible: true, ...sharing(120), sort: 'descending' },
    { key: 'quarter', label: 'Quarter', visible: true, ...sharing(100) },
    { key: 'description', label: 'Description', visible: true, ...sharing(200) },
    { key: 'amount', label: 'Amount', visible: true, ...sharing(130), format: 'currency', sort: 'descending' },
];

export const compareInvoices: Comparisons<InvoiceColumn, IssuedInvoice> = {
    number: (a, b) => a.number.localeCompare(b.number, 'en', { numeric: true }),
    client: (a, b) => a.customer.name.localeCompare(b.customer.name, 'en'),
    date: (a, b) => a.received_on.localeCompare(b.received_on) || a.id - b.id,
    amount: (a, b) => a.amount - b.amount,
};

export const yearOf = ({ received_on }: IssuedInvoice) => received_on.slice(0, 4);

export function findInvoices(invoices: IssuedInvoice[], { tab, search, filters }: InvoiceView) {
    return invoices.filter(
        (invoice) =>
            (tab === 'all' || quarterOf(invoice.received_on) === Number(tab)) &&
            passes(filters, { year: yearOf(invoice), client: invoice.customer.name }) &&
            hasWords(search, [
                invoice.number,
                invoice.customer.name,
                invoice.note,
                formatDate(invoice.received_on),
                `Q${quarterOf(invoice.received_on)}`,
            ]),
    );
}
