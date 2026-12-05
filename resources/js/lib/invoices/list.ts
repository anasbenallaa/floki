import { formatDate } from '@/lib/dates';
import { quarterOf } from '@/lib/income';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import { type Comparisons, type ListColumn, type ListView, passes } from '@/lib/lists';
import { hasWords } from '@/lib/search';

export type QuarterTab = 'all' | '1' | '2' | '3' | '4';

/** Which invoices the list shows. */
export type InvoiceView = ListView<QuarterTab, 'year' | 'client' | 'status'>;

export type InvoiceColumn = 'number' | 'client' | 'status' | 'date' | 'quarter' | 'description' | 'amount';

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
    { key: 'status', label: 'Status', visible: true, ...sharing(100) },
    { key: 'date', label: 'Date', visible: true, ...sharing(120), sort: 'descending' },
    { key: 'quarter', label: 'Quarter', visible: true, ...sharing(100) },
    { key: 'description', label: 'Description', visible: true, ...sharing(200) },
    { key: 'amount', label: 'Amount', visible: true, ...sharing(130), format: 'currency', sort: 'descending' },
];

export const compareInvoices: Comparisons<InvoiceColumn, IssuedInvoice> = {
    number: (a, b) => a.number.localeCompare(b.number, 'en', { numeric: true }),
    client: (a, b) => a.customer.name.localeCompare(b.customer.name, 'en'),
    date: (a, b) => a.issued_on.localeCompare(b.issued_on) || a.id - b.id,
    amount: (a, b) => a.total - b.total,
};

export const yearOf = ({ issued_on }: IssuedInvoice) => issued_on.slice(0, 4);

/** Proformas become invoices once they're paid. */
export const statusOf = ({ proforma }: IssuedInvoice) => (proforma ? 'Proforma' : 'Invoice');

export const descriptionOf = ({ lines }: IssuedInvoice) => lines.map(({ description }) => description).join(', ');

export function findInvoices(invoices: IssuedInvoice[], { tab, search, filters }: InvoiceView) {
    return invoices.filter(
        (invoice) =>
            (tab === 'all' || quarterOf(invoice.issued_on) === Number(tab)) &&
            passes(filters, { year: yearOf(invoice), client: invoice.customer.name, status: statusOf(invoice) }) &&
            hasWords(search, [
                invoice.number,
                invoice.customer.name,
                statusOf(invoice),
                descriptionOf(invoice),
                formatDate(invoice.issued_on),
                `Q${quarterOf(invoice.issued_on)}`,
            ]),
    );
}
