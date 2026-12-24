import type { PaperSettings } from '@/lib/invoices/blocks';

export type OrganizationType = 'self-employed' | 'llc';

export const currencies = { 'self-employed': 'MAD', llc: 'USD' } as const;

export interface Invoice {
    number: string;
    /** Until it's paid. */
    proforma: boolean;
    date: Date;
    dueDate: Date;
    currency: string;
    /** The identifier is the number of an identity card, or of a company. */
    customer: {
        name: string;
        identifier: string;
        address: string;
        email: string;
        /** The intra-EU one of a company in Europe. */
        vatNumber: string;
        /** The 14 digits of a company in France, which start with its SIREN. */
        siret: string;
    };
    items: { description: string; quantity: number; price: number }[];
    /** From 0 to 1. */
    taxRate: number;
    /** Only printed when the invoice has one. */
    note?: string | null;
}

/** How a design writes dates and amounts. */
export type Format = Pick<PaperSettings, 'locale' | 'dates' | 'currency'>;

const day = 24 * 60 * 60 * 1000;

/** Shows what a design looks like. */
export function sampleInvoice(organization: OrganizationType, { locale }: Format): Invoice {
    const isLLC = organization === 'llc';
    const descriptions = locale.startsWith('fr')
        ? ['Création de site web', 'Développement, par jour', 'Hébergement, par mois']
        : ['Website design', 'Development, per day', 'Hosting, per month'];

    return {
        number: isLLC ? 'INV-0001' : `${new Date().getFullYear()}001`,
        proforma: false,
        date: new Date(),
        dueDate: new Date(Date.now() + 30 * day),
        currency: currencies[organization],
        customer: {
            name: 'Northwind Studio',
            identifier: isLLC ? '98-7654321' : 'ICE 009876543000021',
            address: '48 Harbour Street\nLondon SE1 2PX',
            email: 'billing@northwind.example',
            vatNumber: '',
            siret: '',
        },
        items: [
            { description: descriptions[0], quantity: 1, price: 2400 },
            { description: descriptions[1], quantity: 5, price: 450 },
            { description: descriptions[2], quantity: 12, price: 25 },
        ],
        taxRate: 0.2,
    };
}

/** Rounded to cents as the server does, since quantities can have decimals. */
export const amountOf = ({ quantity, price }: Invoice['items'][number]) =>
    Math.round(quantity * Math.round(price * 100)) / 100;

export function subtotalOf({ items }: Invoice) {
    return items.reduce((sum, item) => sum + amountOf(item), 0);
}

export function taxOf(invoice: Invoice) {
    return subtotalOf(invoice) * invoice.taxRate;
}

export function formatMoney(
    amount: number,
    { currency: code }: Invoice,
    { locale, currency }: Format,
    { hideZeroCents = false } = {},
) {
    const options: Intl.NumberFormatOptions = {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2,
        trailingZeroDisplay: hideZeroCents ? 'stripIfInteger' : 'auto',
    };
    // A design that writes dirhams as "Dhs" has no word for euros, which are in euros whatever the design says...
    const formatted =
        currency && code !== 'EUR'
            ? `${amount.toLocaleString(locale, options)}\u00a0${currency}`
            : amount.toLocaleString(locale, { ...options, style: 'currency', currency: code });

    // French has narrow spaces between thousands, which are hard to see in some fonts...
    return formatted.replaceAll('\u202f', '\u00a0');
}

/** What the paper is called. */
export function titleOf({ proforma }: Invoice, { locale }: Format) {
    if (locale.startsWith('fr')) return proforma ? 'Facture proforma' : 'Facture';

    return proforma ? 'Proforma invoice' : 'Invoice';
}

export function formatDate(date: Date, { locale, dates }: Format) {
    return date.toLocaleDateString(
        locale,
        dates === 'numbers' ? { day: '2-digit', month: '2-digit', year: 'numeric' } : { dateStyle: 'long' },
    );
}
