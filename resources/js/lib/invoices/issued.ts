import { today } from '@/lib/dates';
import { type IncomeData, incomeData, incomeInput, nameIn, newIncomeData } from '@/lib/income-form';
import { currencies, type Format, type Invoice, type OrganizationType } from '@/lib/invoices/invoice';
import { completeLayout, type Layout } from '@/lib/invoices/layout';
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
}

/** An invoice that was given out, with the income that it's for. */
export interface IssuedInvoice {
    id: number;
    number: string;
    /** Nothing for the default design. */
    invoice_design_id: number | null;
    customer: Customer;
    client_id: number | null;
    /** In cents. */
    amount: number;
    received_on: string;
    note: string | null;
}

/** What invoices can be filled in with. */
export interface InvoiceChoices {
    organization: InvoiceOrganization;
    clients: (Customer & { id: number })[];
    /** The next number of every year. */
    numbers: Record<string, string>;
}

export interface InvoiceData extends IncomeData {
    number: string;
    /** Empty for the default design. */
    invoice_design_id: string;
}

export function newInvoiceData(numbers: InvoiceChoices['numbers']): InvoiceData {
    const day = today();

    return { ...newIncomeData(day), number: numbers[yearOf(day)] ?? '', invoice_design_id: '' };
}

export const invoiceData = ({ number, invoice_design_id, customer, ...income }: IssuedInvoice): InvoiceData => ({
    ...incomeData({ ...income, name: customer.name }),
    number,
    invoice_design_id: String(invoice_design_id ?? ''),
});

export const invoiceInput = (data: InvoiceData) => incomeInput(data);

/** Changes the income. Unless the user wrote the number, it goes with the year. */
export function withIncome(
    data: InvoiceData,
    income: Partial<IncomeData>,
    numbers: InvoiceChoices['numbers'],
    invoice?: IssuedInvoice,
): InvoiceData {
    const year = yearOf(income.received_on ?? data.received_on);
    const isOwn = data.number !== invoice?.number && !Object.values(numbers).includes(data.number);
    const next = invoice && year === yearOf(invoice.received_on) ? invoice.number : numbers[year];

    return { ...data, ...income, number: isOwn ? data.number : (next ?? data.number) };
}

const yearOf = (day: string) => day.slice(0, 4);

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
    const date = new Date(`${data.received_on || today()}T00:00`);
    const service = format.locale.startsWith('fr') ? 'Prestation de services' : 'Services';

    return {
        number: data.number,
        date,
        // It's paid by then, as there's no income before...
        dueDate: date,
        currency: currencies[organization.type],
        customer: {
            name: customer?.name ?? nameIn(data.client) ?? '',
            identifier: customer?.identifier ?? '',
            address: customer ? addressOf(customer, organization.type, format) : '',
            email: customer?.email ?? '',
        },
        items: [{ description: data.note || service, quantity: 1, price: (parseAmount(data.amount) ?? 0) / 100 }],
        taxRate: 0,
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
export const fileNameOf = ({ number, customer }: Invoice, { locale }: Format) =>
    `${locale.startsWith('fr') ? 'Facture' : 'Invoice'} ${number} - ${customer.name}`;
