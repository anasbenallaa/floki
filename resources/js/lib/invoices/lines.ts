import { parseAmount, sum } from '@/lib/money';

/** A service on an invoice. */
export interface InvoiceLine {
    description: string;
    quantity: number;
    /** In cents, for one. */
    price: number;
}

/** What is typed on a line. The key tells the lines apart, as any of them can be removed. */
export interface LineData {
    key: string;
    description: string;
    quantity: string;
    price: string;
}

let lines = 0;
const nextKey = () => String(++lines);

export const newLine = (): LineData => ({ key: nextKey(), description: '', quantity: '1', price: '' });

export const lineData = ({ description, quantity, price }: InvoiceLine): LineData => ({
    key: nextKey(),
    description,
    quantity: String(quantity),
    price: String(price / 100),
});

/** What the server gets instead. */
export const lineInput = ({ description, quantity, price }: LineData) => ({
    description,
    quantity: parseQuantity(quantity),
    price: parseAmount(price),
});

/** Reads 1.5 and 1,5. Returns null for any other text. */
export function parseQuantity(text: string) {
    const quantity = Number(text.trim().replace(',', '.'));

    return text.trim() && Number.isFinite(quantity) ? quantity : null;
}

/** In cents, rounded as the server does. */
export const amountOf = ({ quantity, price }: LineData) =>
    Math.round((parseQuantity(quantity) ?? 0) * (parseAmount(price) ?? 0));

export const totalOf = (lines: LineData[]) => sum(lines.map(amountOf));
