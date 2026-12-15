import type { PaperSettings } from '@/lib/invoices/blocks';
import {
    formatDate,
    formatMoney,
    type Invoice,
    type OrganizationType,
    subtotalOf,
    taxOf,
    titleOf,
} from '@/lib/invoices/invoice';
import { type Layout, parts, type SavedLayout } from '@/lib/invoices/layout';
import { amountInWords } from '@/lib/invoices/words';

export interface InvoiceDesign {
    id: number;
    name: string;
    is_default: boolean;
    layout: SavedLayout;
    updated_at: string;
}

export interface InvoiceOrganization {
    type: OrganizationType;
    label: string;
    logo_path: string | null;
    signature_path: string | null;
    stamp_path: string | null;
    details: { key: string; label: string; value: string }[];
    designs: InvoiceDesign[];
}

export interface VariableGroup {
    heading: string;
    variables: { key: string; label: string; value: string }[];
}

/** What texts can show with {{key}}. */
export function variablesOf(
    { label, details }: InvoiceOrganization,
    invoice: Invoice,
    layout: Layout,
): VariableGroup[] {
    const { number, date, dueDate, currency, customer } = invoice;
    const format = layout.settings as PaperSettings;
    const subtotal = subtotalOf(invoice);
    const total = showsTax(layout) ? subtotal + taxOf(invoice) : subtotal;

    return [
        { heading: label, variables: details.map((detail) => ({ ...detail, key: `company.${detail.key}` })) },
        {
            heading: 'Invoice',
            variables: [
                { key: 'invoice.title', label: 'Invoice or proforma', value: titleOf(invoice, format) },
                { key: 'invoice.number', label: 'Invoice number', value: number },
                { key: 'invoice.date', label: 'Invoice date', value: formatDate(date, format) },
                { key: 'invoice.due_date', label: 'Due date', value: formatDate(dueDate, format) },
                { key: 'invoice.subtotal', label: 'Subtotal', value: formatMoney(subtotal, invoice, format) },
                { key: 'invoice.total', label: 'Total', value: formatMoney(total, invoice, format) },
                {
                    key: 'invoice.total_in_words',
                    label: 'Total in words',
                    value: amountInWords(total, currency, format.locale),
                },
                { key: 'invoice.currency', label: 'Currency', value: currency },
            ],
        },
        {
            heading: 'Customer',
            variables: [
                { key: 'customer.name', label: 'Customer name', value: customer.name },
                { key: 'customer.identifier', label: 'Customer ICE or identity card', value: customer.identifier },
                { key: 'customer.address', label: 'Customer address', value: customer.address },
                { key: 'customer.email', label: 'Customer email', value: customer.email },
                { key: 'customer.vat_number', label: 'Customer VAT number', value: customer.vatNumber },
                { key: 'customer.siret', label: 'Customer SIRET', value: customer.siret },
            ],
        },
    ];
}

function showsTax(layout: Layout) {
    return parts
        .flatMap((part) => layout[part])
        .some(({ type, hidden, settings }) => type === 'totals' && !hidden && settings.showTax);
}

export const variable = /\{\{\s*([\w.]+)\s*\}\}/g;

/** Replaces the variables, and leaves out the lines, and the parts between dashes, that only have empty ones. */
export function fillVariables(text: string, groups: VariableGroup[]) {
    const values = new Map(groups.flatMap(({ variables }) => variables.map(({ key, value }) => [key, value])));

    const hasValue = (part: string) => {
        const keys = [...part.matchAll(variable)].map(([, key]) => key);

        return keys.length === 0 || keys.some((key) => values.get(key) !== '');
    };

    return text
        .split('\n')
        .filter(hasValue)
        .map((line) => line.split(' - ').filter(hasValue).join(' - '))
        .join('\n')
        .replace(variable, (unknown, key: string) => values.get(key) ?? unknown);
}

/** Shows which details to fill in, when a text has none of them yet. */
export function fillSample(text: string, groups: VariableGroup[]) {
    const labels = groups.map(({ heading, variables }) => ({
        heading,
        variables: variables.map(({ key, label, value }) => ({ key, label, value: value || `[${label}]` })),
    }));

    return fillVariables(text, groups) || fillVariables(text, labels);
}
