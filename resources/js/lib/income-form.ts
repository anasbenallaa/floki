import { type InvoiceLine, type LineData, lineData, lineInput, newLine } from '@/lib/invoices/lines';
import { parseAmount } from '@/lib/money';

/** What is typed about income, which its invoice says too when it has one. */
export interface IncomeData {
    /** The ID of a client, or the name of someone who isn't saved as one. */
    client: string;
    issued_on: string;
    lines: LineData[];
    /** In major units, only for income that has no invoice. */
    amount: string;
    note: string;
}

interface SavedIncome {
    client_id: number | null;
    name: string;
    issued_on: string;
    lines: InvoiceLine[];
    amount?: number;
    note?: string | null;
}

export const newIncomeData = (day: string): IncomeData => ({
    client: '',
    issued_on: day,
    lines: [newLine()],
    amount: '',
    note: '',
});

export const incomeData = ({ client_id, name, issued_on, lines, amount, note }: SavedIncome): IncomeData => ({
    client: client_id ? String(client_id) : named(name),
    issued_on,
    lines: lines.map(lineData),
    amount: amount ? String(amount / 100) : '',
    note: note ?? '',
});

/** What the server gets instead, for income that has an invoice. */
export function incomeInput({ client, issued_on, lines }: IncomeData) {
    const name = nameIn(client);

    return {
        issued_on,
        client_id: name === undefined ? client : null,
        client_name: name,
        lines: lines.map(lineInput),
    };
}

/** What the server gets for income that has no invoice. */
export function invoicelessInput({ client, issued_on, amount, note }: IncomeData) {
    const name = nameIn(client);

    return {
        client_id: name === undefined ? client : null,
        client_name: name,
        received_on: issued_on,
        amount: parseAmount(amount) ?? 0,
        note: note.trim() || null,
    };
}

export const named = (name: string) => `name:${name}`;
export const nameIn = (client: string) => client.match(/^name:(.*)$/s)?.[1];
