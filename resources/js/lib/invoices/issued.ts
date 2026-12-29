import { today } from '@/lib/dates';
import { currencyOfInvoice } from '@/lib/income';
import { type IncomeData, incomeData, incomeInput, nameIn, newIncomeData } from '@/lib/income-form';
import { currencies, type Format, type Invoice, type OrganizationType, titleOf } from '@/lib/invoices/invoice';
import { completeLayout, type Layout } from '@/lib/invoices/layout';
import { type InvoiceLine, parseQuantity } from '@/lib/invoices/lines';
import { stylesFor } from '@/lib/invoices/presets';
import type { InvoiceDesign, InvoiceOrganization } from '@/lib/invoices/variables';
import { parseAmount } from '@/lib/money';

/** Who an invoice is for. */
export interface Customer {
    name: string;
    /** The number of a company or an identity card. */
    identifier: string;
    /** Without the country. */
    address: string;
    country: string;
    email: string;
    vat_number: string;
    siret: string;
}

/** An invoice that was given out. It's a proforma until it's paid, and then it has its income. */
export interface IssuedInvoice {
    id: number;
    number: string;
    /** Nothing for the default design. */
    invoice_design_id: number | null;
    customer: Customer;
    client_id: number | null;
    issued_on: string;
    lines: InvoiceLine[];
    proforma: boolean;
    /** In cents. */
    total: number;
    /** Nothing for dirhams. */
    currency: string | null;
    /** Only for an invoice that the user wrote a note on, which is printed on it. */
    note?: string | null;
    /** Its income is in a declared quarter, so it can't be changed. */
    locked?: boolean;
}

/** The next number of every year. */
export type Numbers = Record<string, string>;

/** What invoices can be filled in with. */
export interface InvoiceChoices {
    organization: InvoiceOrganization;
    clients: (Customer & { id: number })[];
    /** Proformas count on their own. */
    numbers: { proforma: Numbers; invoice: Numbers };
}

export interface InvoiceData extends IncomeData {
    number: string;
    /** Empty for the default design. */
    invoice_design_id: string;
}

export function newInvoiceData({ proforma }: InvoiceChoices['numbers']): InvoiceData {
    const day = today();

    return { ...newIncomeData(day), number: proforma[yearOf(day)] ?? '', invoice_design_id: '' };
}

export const invoiceData = ({ number, invoice_design_id, customer, note, ...details }: IssuedInvoice): InvoiceData => ({
    ...incomeData({ ...details, name: customer.name }),
    number,
    invoice_design_id: String(invoice_design_id ?? ''),
    note: note ?? '',
});

/** The invoice page also sends the number and the design, which the income page leaves as they are. */
export const invoiceInput = (data: InvoiceData) => ({
    ...incomeInput(data),
    number: data.number,
    invoice_design_id: data.invoice_design_id || null,
    note: data.note.trim() || null,
});

/** The numbers that an invoice counts on from, which a new one has as a proforma. */
export const numbersOf = ({ proforma, invoice }: InvoiceChoices['numbers'], issued?: IssuedInvoice) =>
    issued && !issued.proforma ? invoice : proforma;

/** Changes the details. Unless the user wrote the number, it goes with the year. */
export function withDetails(
    data: InvoiceData,
    details: Partial<IncomeData>,
    numbers: Numbers,
    invoice?: IssuedInvoice,
): InvoiceData {
    const year = yearOf(details.issued_on ?? data.issued_on);
    const isOwn = data.number !== invoice?.number && !Object.values(numbers).includes(data.number);
    const next = invoice && year === yearOf(invoice.issued_on) ? invoice.number : numbers[year];

    return { ...data, ...details, number: isOwn ? data.number : (next ?? data.number) };
}

export const yearOf = (day: string) => day.slice(0, 4);

/** Fills in the paper. Until another one is chosen, the customer stays as the invoice has them. */
export function paperInvoice(
    data: InvoiceData,
    { organization, clients }: Pick<InvoiceChoices, 'organization' | 'clients'>,
    format: Format,
    invoice?: IssuedInvoice,
): Invoice {
    const customer =
        invoice && data.client === invoiceData(invoice).client
            ? invoice.customer
            : clients.find(({ id }) => String(id) === data.client);
    const date = new Date(`${data.issued_on || today()}T00:00`);

    return {
        number: data.number,
        proforma: invoice?.proforma ?? true,
        date,
        // Invoices are made once they're paid...
        dueDate: date,
        currency:
            organization.type === 'self-employed'
                ? currencyOfInvoice(invoice, customer?.country)
                : currencies[organization.type],
        customer: {
            name: customer?.name ?? nameIn(data.client) ?? '',
            identifier: customer?.identifier ?? '',
            address: customer ? addressOf(customer, organization.type, format) : '',
            email: customer?.email ?? '',
            vatNumber: customer?.vat_number ?? '',
            siret: customer?.siret ?? '',
        },
        items: data.lines.map(({ description, quantity, price }) => ({
            description,
            quantity: parseQuantity(quantity) ?? 0,
            price: (parseAmount(price) ?? 0) / 100,
        })),
        taxRate: 0,
        note: data.note,
    };
}

const homes: Record<OrganizationType, string> = { 'self-employed': 'MA', llc: 'US' };

/** Names the country of customers abroad. */
function addressOf({ address, country }: Customer, organization: OrganizationType, { locale }: Format) {
    if (!country || country === homes[organization]) return address;

    const name = new Intl.DisplayNames(locale, { type: 'region' }).of(country);

    return [address, name].filter(Boolean).join('\n');
}

/** The chosen design, or the default one. New organizations don't have any. */
export const designOf = ({ invoice_design_id }: InvoiceData, { designs }: InvoiceOrganization) =>
    designs.find(({ id }) => String(id) === invoice_design_id) ?? designs.find(({ is_default }) => is_default);

/** The layout of a design. Without one, it's the first template. */
export const layoutOf = (design: InvoiceDesign | undefined, type: OrganizationType): Layout =>
    design ? completeLayout(design.layout) : stylesFor(type)[0].create(type);

/** What the file of an invoice is called. */
export const fileNameOf = (invoice: Invoice, format: Format) =>
    `${titleOf(invoice, format)} ${invoice.number} - ${invoice.customer.name}`;
